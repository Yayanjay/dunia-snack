# Dunia Snack ERP v2.1 — Arsitektur & Skema Database

## 1. Stack Teknologi

| Lapisan | Teknologi | Catatan Teknis |
|---|---|---|
| **Frontend** | Svelte 5 + Vite + Tailwind CSS v3 | PWA app-shell (`sw.js`), layout adaptif Desktop Sidebar vs Mobile 3-Tab (`899px` breakpoint), zero external font CDN |
| **Backend** | Go 1.24 + `chi/v5` + `shopspring/decimal` | Single static binary (`CGO_ENABLED=0`), JSON envelope standar, session cookie HMAC `HttpOnly` + rate limit login PIN |
| **Database** | **SQLite** (`modernc.org/sqlite`) | Pure-Go single-file SQLite (`/app/data/dunia_snack.db`), `PRAGMA journal_mode = WAL`, `PRAGMA foreign_keys = ON`, `PRAGMA busy_timeout = 5000`, `MaxOpenConns(1)`, transaksi `BEGIN IMMEDIATE`, 100% raw parameterized SQL |

---

## 2. Aliran Data Inti

```text
[Kulakan Multi-Pack] ──▶ bulk_purchases (1 lot: pack_weight_grams × pack_qty + shipping_cost)
                              │
[Restok Kemasan] ──────▶ packaging_materials (weighted average avg_unit_cost)
                              │
                              ▼  BEGIN IMMEDIATE (Atomik)
[Repack Studio] ───────▶ repacking_batches + repacking_outputs
                              ├── Kurangi bulk_purchases.remaining_weight_grams
                              ├── Kurangi packaging_materials.current_stock (BOM)
                              ├── Tambah product_variants.current_stock & perbarui hpp_avg / hpp_last
                              └── Jika owner_tasting_grams > 0 ──▶ stock_adjustments (OWNER_CONSUMPTION)
                              │
                              ▼  BEGIN IMMEDIATE (Atomik)
[POS Kasir / Opname] ──▶ sales + sale_items (snapshot unit_cost = hpp_avg)
                              ├── Idempotency key mencegah double-checkout
                              ├── Void mengembalikan stok + catat SALE_VOID
                              └── Tutup Meja memecah selisih menjadi HONESTY_BOX sale vs AUDIT_SHRINKAGE
```

---

## 3. Skema Database SQLite (13 Tabel Embedded Migrations)

Migrasi berada di `backend/migrations/` (`000001_init_schema.up.sql` & `000002_seed_initial_catalog.up.sql`) dan dibundel langsung ke binary lewat `embed.FS`:

1. `products` — Master jenis snack.
2. `product_variants` — Varian jual (`Small 50g`, `Regular 100g`), harga jual, `hpp_avg`, `hpp_last`, stok siap jual.
3. `packaging_materials` — Daftar pouch, stiker, silica gel (`avg_unit_cost` presisi `TEXT`, `current_stock`).
4. `variant_packaging_bom` — Resep kebutuhan bahan kemasan per 1 pack varian.
5. `bulk_purchases` — Lot kulakan karung curah dengan rincian multi-pack (`pack_weight_grams`, `pack_qty`, `unit_pack_price`, `shipping_cost`, `cost_per_gram`).
6. `packaging_purchases` — Histori restok bahan kemasan.
7. `repacking_batches` — Sesi penimbangan & pembungkusan.
8. `repacking_outputs` — Hasil pack per varian beserta `unit_hpp` batch tersebut.
9. `sales` — Header transaksi POS & rekonsiliasi kejujuran (`CASH`, `QRIS`, `TRANSFER`, `is_void`, `idempotency_key`).
10. `sale_items` — Detail baris item penjualan dengan snapshot HPP (`unit_cost`).
11. `stock_opnames` — Sesi hitung fisik Tutup Meja.
12. `stock_opname_items` — Hitungan fisik, `honesty_sold_qty`, dan `variance_qty`.
13. `stock_adjustments` — Ledger terpusat untuk `OWNER_CONSUMPTION`, `WASTE_DAMAGE`, `AUDIT_SHRINKAGE`, `AUDIT_SURPLUS`, dan `SALE_VOID`.
