-- Migration 000003: Create raw bulk lots, repacking batches, repacking outputs, and stock adjustments

-- 1. Raw Bulk Lots (Raw snack bulk sacks bought by weight, e.g. 5kg sack)
CREATE TABLE IF NOT EXISTS raw_bulk_lots (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    purchase_date DATE NOT NULL DEFAULT CURRENT_DATE,
    gross_weight_grams NUMERIC(12, 2) NOT NULL CHECK (gross_weight_grams > 0),
    remaining_weight_grams NUMERIC(12, 2) NOT NULL CHECK (remaining_weight_grams >= 0),
    total_cost NUMERIC(14, 2) NOT NULL CHECK (total_cost > 0),
    cost_per_gram NUMERIC(14, 6) NOT NULL CHECK (cost_per_gram > 0),
    vendor_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_remaining_le_gross CHECK (remaining_weight_grams <= gross_weight_grams)
);
CREATE INDEX IF NOT EXISTS idx_raw_bulk_lots_product ON raw_bulk_lots(product_id);
CREATE INDEX IF NOT EXISTS idx_raw_bulk_lots_remaining ON raw_bulk_lots(product_id, remaining_weight_grams) 
WHERE remaining_weight_grams > 0;

-- 2. Repacking Batches (Session converting bulk raw material into retail packs)
CREATE TABLE IF NOT EXISTS repacking_batches (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    bulk_lot_id UUID NOT NULL REFERENCES raw_bulk_lots(id) ON DELETE RESTRICT,
    batch_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    weight_used_grams NUMERIC(12, 2) NOT NULL CHECK (weight_used_grams > 0),
    waste_weight_grams NUMERIC(12, 2) NOT NULL DEFAULT 0.00 CHECK (waste_weight_grams >= 0),
    owner_tasting_grams NUMERIC(12, 2) NOT NULL DEFAULT 0.00 CHECK (owner_tasting_grams >= 0),
    total_packaging_cost NUMERIC(14, 2) NOT NULL DEFAULT 0.00 CHECK (total_packaging_cost >= 0),
    total_batch_cost NUMERIC(14, 2) NOT NULL DEFAULT 0.00 CHECK (total_batch_cost >= 0),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_batch_weights CHECK (waste_weight_grams + owner_tasting_grams <= weight_used_grams)
);
CREATE INDEX IF NOT EXISTS idx_repacking_batches_bulk_lot ON repacking_batches(bulk_lot_id);
CREATE INDEX IF NOT EXISTS idx_repacking_batches_date ON repacking_batches(batch_date);

-- 3. Repacking Outputs (Finished retail packs created in the session + computed HPP)
CREATE TABLE IF NOT EXISTS repacking_outputs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    batch_id UUID NOT NULL REFERENCES repacking_batches(id) ON DELETE CASCADE,
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    units_produced INTEGER NOT NULL CHECK (units_produced > 0),
    unit_hpp NUMERIC(14, 2) NOT NULL CHECK (unit_hpp >= 0),
    CONSTRAINT uq_batch_variant_output UNIQUE (batch_id, variant_id)
);
CREATE INDEX IF NOT EXISTS idx_repacking_outputs_batch ON repacking_outputs(batch_id);
CREATE INDEX IF NOT EXISTS idx_repacking_outputs_variant ON repacking_outputs(variant_id);

-- 4. Stock Adjustments (Traceable inventory write-offs: Owner prive, waste, shrinkage)
CREATE TABLE IF NOT EXISTS stock_adjustments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    variant_id UUID REFERENCES product_variants(id) ON DELETE RESTRICT,
    bulk_lot_id UUID REFERENCES raw_bulk_lots(id) ON DELETE RESTRICT,
    adjustment_type VARCHAR(30) NOT NULL CHECK (adjustment_type IN (
        'OWNER_CONSUMPTION', 'WASTE_DAMAGE', 'AUDIT_SHRINKAGE', 'AUDIT_SURPLUS'
    )),
    quantity NUMERIC(12, 2) NOT NULL, -- Integer packs for variant, grams for bulk
    cost_amount NUMERIC(14, 2) NOT NULL CHECK (cost_amount >= 0),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_adjustment_target CHECK (variant_id IS NOT NULL OR bulk_lot_id IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS idx_stock_adjustments_created ON stock_adjustments(created_at);
CREATE INDEX IF NOT EXISTS idx_stock_adjustments_type ON stock_adjustments(adjustment_type);
