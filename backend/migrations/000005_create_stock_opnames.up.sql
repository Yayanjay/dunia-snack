-- Migration: 000005_create_stock_opnames.up.sql
-- Description: Create stock_opnames and stock_opname_items tables for physical audit reconciliation

CREATE TABLE IF NOT EXISTS stock_opnames (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    opname_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    total_shrinkage_cost NUMERIC(14, 2) NOT NULL DEFAULT 0 CHECK (total_shrinkage_cost >= 0),
    total_surplus_cost NUMERIC(14, 2) NOT NULL DEFAULT 0 CHECK (total_surplus_cost >= 0),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stock_opnames_date ON stock_opnames(opname_date);

CREATE TABLE IF NOT EXISTS stock_opname_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    opname_id UUID NOT NULL REFERENCES stock_opnames(id) ON DELETE CASCADE,
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    system_stock INT NOT NULL,
    physical_count INT NOT NULL CHECK (physical_count >= 0),
    difference_qty INT NOT NULL,
    unit_cost NUMERIC(14, 2) NOT NULL CHECK (unit_cost >= 0),
    total_discrepancy_cost NUMERIC(14, 2) NOT NULL CHECK (total_discrepancy_cost >= 0),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stock_opname_items_opname ON stock_opname_items(opname_id);
CREATE INDEX IF NOT EXISTS idx_stock_opname_items_variant ON stock_opname_items(variant_id);
