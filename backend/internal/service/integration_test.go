package service

import (
	"context"
	"testing"
	"time"

	"dunia-snack-erp/backend/internal/domain"
	"dunia-snack-erp/backend/internal/repository"
	"dunia-snack-erp/backend/migrations"
)

func setupTestEnv(t *testing.T) (
	ctx context.Context,
	cat *CatalogService,
	proc *ProcurementService,
	repk *RepackingService,
	sale *SaleService,
	opn *OpnameService,
	rep *ReportService,
) {
	t.Helper()
	db, err := repository.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite memory: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx = context.Background()
	if err := repository.RunMigrations(ctx, db, migrations.Files); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	catRepo := repository.NewCatalogRepository(db)
	procRepo := repository.NewProcurementRepository(db)
	repkRepo := repository.NewRepackingRepository(db)
	saleRepo := repository.NewSaleRepository(db)
	opnRepo := repository.NewOpnameRepository(db)
	repRepo := repository.NewReportRepository(db, catRepo)

	return ctx,
		NewCatalogService(catRepo),
		NewProcurementService(procRepo),
		NewRepackingService(repkRepo),
		NewSaleService(saleRepo),
		NewOpnameService(opnRepo),
		NewReportService(repRepo)
}

func TestEndToEndERPFlowInSQLite(t *testing.T) {
	ctx, cat, proc, repk, sale, opn, rep := setupTestEnv(t)

	// 1. Verify starter seed catalog (3 snacks, 6 variants, 4 packaging materials).
	variants, err := cat.ListVariants(ctx)
	if err != nil {
		t.Fatalf("list variants: %v", err)
	}
	if len(variants) != 6 {
		t.Fatalf("expected 6 seeded variants, got %d", len(variants))
	}

	materials, err := cat.ListMaterials(ctx)
	if err != nil {
		t.Fatalf("list materials: %v", err)
	}
	if len(materials) != 4 {
		t.Fatalf("expected 4 seeded materials, got %d", len(materials))
	}

	// Basreng Small 50g = c0000000-0000-0000-0000-000000000001
	const basrengID = "b0000000-0000-0000-0000-000000000001"
	const varSmallID = "c0000000-0000-0000-0000-000000000001"
	const pouch9x15ID = "a0000000-0000-0000-0000-000000000001"
	const stickerID = "a0000000-0000-0000-0000-000000000003"

	today := time.Now().UTC().Format("2006-01-02")

	// 2. Multi-pack Kulakan: 3 x 1kg @ Rp 35.000 + Rp 15.000 ongkir = 3000g, Rp 120.000 (Rp 40/g).
	bulk, err := proc.CreateBulkPurchase(ctx, domain.CreateBulkPurchaseRequest{
		ProductID:       basrengID,
		PurchaseDate:    today,
		PackWeightGrams: 1000,
		PackQty:         3,
		UnitPackPrice:   35000,
		ShippingCost:    15000,
		VendorNotes:     "Basreng Barokah",
	})
	if err != nil {
		t.Fatalf("create bulk purchase: %v", err)
	}
	if bulk.GrossWeightGrams != 3000 || bulk.TotalCost != 120000 {
		t.Fatalf("unexpected bulk totals: gross=%d cost=%d", bulk.GrossWeightGrams, bulk.TotalCost)
	}

	// 3. Repack MUST fail atomically when packaging stock is 0 (no bulk weight lost!).
	_, err = repk.ExecuteRepackingBatch(ctx, domain.CreateRepackingRequest{
		BulkPurchaseID:  bulk.ID,
		WeightUsedGrams: 500,
		Outputs:         []domain.RepackingOutputInput{{VariantID: varSmallID, UnitsProduced: 8}},
	})
	if err == nil {
		t.Fatal("expected repack error due to insufficient packaging")
	}

	bulksAfterFail, _ := proc.ListBulkPurchases(ctx, true)
	if bulksAfterFail[0].RemainingWeightGrams != 3000 {
		t.Fatalf("expected atomic rollback keeping remaining_weight=3000, got %d", bulksAfterFail[0].RemainingWeightGrams)
	}

	// 4. Restock packaging (100 Pouch 9x15 @ 35.000 total, 100 Sticker @ 15.000 total).
	if _, err := proc.CreatePackagingPurchase(ctx, domain.CreatePackagingPurchaseRequest{
		MaterialID: pouch9x15ID, PurchaseDate: today, QuantityAdded: 100, TotalCost: 35000,
	}); err != nil {
		t.Fatalf("restock pouch: %v", err)
	}
	if _, err := proc.CreatePackagingPurchase(ctx, domain.CreatePackagingPurchaseRequest{
		MaterialID: stickerID, PurchaseDate: today, QuantityAdded: 100, TotalCost: 15000,
	}); err != nil {
		t.Fatalf("restock sticker: %v", err)
	}

	// 5. Execute real Repack Batch: 1000g used, 40g waste, 10g owner tasting => 12 Small 50g packs.
	// Snack allocatable = (1000 - 10) * 40 = 39.600 / 12 = 3.300 + 500 pkg = HPP 3.800. Tasting = 400.
	batch, err := repk.ExecuteRepackingBatch(ctx, domain.CreateRepackingRequest{
		BulkPurchaseID:    bulk.ID,
		WeightUsedGrams:   1000,
		WasteWeightGrams:  40,
		OwnerTastingGrams: 10,
		Notes:             "Batch pagi",
		Outputs:           []domain.RepackingOutputInput{{VariantID: varSmallID, UnitsProduced: 12}},
	})
	if err != nil {
		t.Fatalf("execute repack batch: %v", err)
	}
	if batch.Outputs[0].UnitHPP != 3800 {
		t.Fatalf("expected UnitHPP=3800, got %d", batch.Outputs[0].UnitHPP)
	}

	// 6. POS Sale + Idempotency key replay check.
	s1, err := sale.CreateSale(ctx, domain.CreateSaleRequest{
		SaleChannel:    "DIRECT",
		PaymentMethod:  "QRIS",
		IdempotencyKey: "pos-key-001",
		Notes:          "Beli 3 pack",
		Items:          []domain.SaleItemInput{{VariantID: varSmallID, Quantity: 3}},
	})
	if err != nil {
		t.Fatalf("create sale: %v", err)
	}
	if s1.TotalAmount != 15000 || s1.TotalCOGS != 11400 || s1.GrossProfit != 3600 {
		t.Fatalf("unexpected sale amounts: amt=%d cogs=%d profit=%d", s1.TotalAmount, s1.TotalCOGS, s1.GrossProfit)
	}

	// Replay same idempotency key -> same sale ID, stock remains 9 (12 - 3).
	sReplay, err := sale.CreateSale(ctx, domain.CreateSaleRequest{
		SaleChannel:    "DIRECT",
		PaymentMethod:  "QRIS",
		IdempotencyKey: "pos-key-001",
		Items:          []domain.SaleItemInput{{VariantID: varSmallID, Quantity: 3}},
	})
	if err != nil || sReplay.ID != s1.ID {
		t.Fatalf("idempotency replay mismatch: err=%v id=%s vs %s", err, sReplay.ID, s1.ID)
	}

	// 7. Void guard & same-day void: sell 1 then void it -> stock goes 9 -> 8 -> 9.
	sToVoid, err := sale.CreateSale(ctx, domain.CreateSaleRequest{
		SaleChannel: "DIRECT", PaymentMethod: "CASH",
		Items: []domain.SaleItemInput{{VariantID: varSmallID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create sale to void: %v", err)
	}
	if _, err := sale.VoidSale(ctx, sToVoid.ID, domain.VoidSaleRequest{Reason: "Salah pencet"}); err != nil {
		t.Fatalf("void sale: %v", err)
	}
	if _, err := sale.VoidSale(ctx, sToVoid.ID, domain.VoidSaleRequest{Reason: "Double void"}); err == nil {
		t.Fatal("expected error on double void")
	}

	// 8. Quick 2-tap Ngemil 1 pack (-1 pack @ 3800): stock goes 9 -> 8.
	if _, err := sale.CreateQuickAdjustment(ctx, domain.CreateAdjustmentRequest{
		VariantID: varSmallID, AdjustmentType: "OWNER_CONSUMPTION", Quantity: 1, Notes: "Ngemil",
	}); err != nil {
		t.Fatalf("quick adjustment: %v", err)
	}

	// 9. Opname Tutup Meja: system has 8 packs; physical count is 5 (missing 3).
	// Split: 2 sold in Honesty Box (CASH -> +10000 rev, +7600 cogs, +2400 profit) + 1 missing (AUDIT_SHRINKAGE = 3800).
	opname, err := opn.ExecuteOpname(ctx, domain.CreateOpnameRequest{
		PaymentMethod: "CASH",
		Notes:         "Tutup meja sore",
		Items: []domain.OpnameItemInput{
			{VariantID: varSmallID, PhysicalCount: 5, HonestySoldQty: 2},
		},
	})
	if err != nil {
		t.Fatalf("execute opname: %v", err)
	}
	if opname.TotalHonestyRevenue != 10000 || opname.TotalShrinkageCost != 3800 {
		t.Fatalf("unexpected opname totals: rev=%d shrink=%d", opname.TotalHonestyRevenue, opname.TotalShrinkageCost)
	}

	// 10. Report P&L Waterfall verification:
	// Gross Income = 15.000 (QRIS) + 10.000 (Honesty CASH) = 25.000
	// COGS = 11.400 + 7.600 = 19.000
	// Gross Profit = 6.000
	// Losses = 400 (tasting) + 3.800 (ngemil pack) + 3.800 (shrinkage) = 8.000
	// Net Income = 6.000 - 8.000 = -2.000
	// Pack asset = 5 * 3.800 = 19.000
	// Bulk asset = 2000g * 40 = 80.000
	// Pkg asset = 88 pouch * 350 + 88 sticker * 150 = 44.000
	// Total asset = 143.000
	summary, err := rep.GetSummary(ctx, today, today, 0)
	if err != nil {
		t.Fatalf("report summary: %v", err)
	}
	if summary.GrossIncome != 25000 || summary.COGS != 19000 || summary.GrossProfit != 6000 {
		t.Fatalf("unexpected P&L top lines: GI=%d COGS=%d GP=%d", summary.GrossIncome, summary.COGS, summary.GrossProfit)
	}
	if summary.NetLoss != 8000 || summary.NetIncome != -2000 {
		t.Fatalf("unexpected losses/net: loss=%d net=%d", summary.NetLoss, summary.NetIncome)
	}
	if summary.TotalAssetValue != 143000 {
		t.Fatalf("expected TotalAssetValue=143000, got %d", summary.TotalAssetValue)
	}
	if summary.PaymentSplit.QRIS != 15000 || summary.PaymentSplit.Cash != 10000 {
		t.Fatalf("unexpected payment split: %+v", summary.PaymentSplit)
	}
}
