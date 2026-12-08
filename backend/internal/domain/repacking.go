package domain

type RepackingOutput struct {
	ID            string `json:"id"`
	BatchID       string `json:"batch_id"`
	VariantID     string `json:"variant_id"`
	VariantLabel  string `json:"variant_label"`
	UnitsProduced int64  `json:"units_produced"`
	UnitHPP       int64  `json:"unit_hpp"`
}

type RepackingBatch struct {
	ID                 string            `json:"id"`
	BulkPurchaseID     string            `json:"bulk_purchase_id"`
	ProductName        string            `json:"product_name"`
	BatchAt            string            `json:"batch_at"`
	WeightUsedGrams    int64             `json:"weight_used_grams"`
	WasteWeightGrams   int64             `json:"waste_weight_grams"`
	OwnerTastingGrams  int64             `json:"owner_tasting_grams"`
	TotalPackagingCost int64             `json:"total_packaging_cost"`
	TotalBatchCost     int64             `json:"total_batch_cost"`
	Notes              string            `json:"notes"`
	CreatedAt          string            `json:"created_at"`
	Outputs            []RepackingOutput `json:"outputs"`
}

type RepackingOutputInput struct {
	VariantID     string `json:"variant_id"`
	UnitsProduced int64  `json:"units_produced"`
}

type CreateRepackingRequest struct {
	BulkPurchaseID    string                 `json:"bulk_purchase_id"`
	WeightUsedGrams   int64                  `json:"weight_used_grams"`
	WasteWeightGrams  int64                  `json:"waste_weight_grams"`
	OwnerTastingGrams int64                  `json:"owner_tasting_grams"`
	Notes             string                 `json:"notes"`
	Outputs           []RepackingOutputInput `json:"outputs"`
}
