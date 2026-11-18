-- Migration: 000004_create_sales.up.sql
-- Description: Create sales_transactions and sales_items tables for atomic POS checkout

CREATE TABLE IF NOT EXISTS sales_transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sale_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    total_amount NUMERIC(14, 2) NOT NULL CHECK (total_amount >= 0),
    total_cogs NUMERIC(14, 2) NOT NULL CHECK (total_cogs >= 0),
    payment_method VARCHAR(20) NOT NULL CHECK (payment_method IN ('CASH', 'QRIS', 'TRANSFER')),
    notes TEXT,
    is_void BOOLEAN NOT NULL DEFAULT FALSE,
    void_reason TEXT,
    voided_at TIMESTAMPTZ,
    idempotency_key VARCHAR(120) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sales_transactions_time ON sales_transactions(sale_time);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_void ON sales_transactions(is_void);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_idempotency ON sales_transactions(idempotency_key);

CREATE TABLE IF NOT EXISTS sales_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sale_id UUID NOT NULL REFERENCES sales_transactions(id) ON DELETE CASCADE,
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(14, 2) NOT NULL CHECK (unit_price >= 0),
    unit_cogs NUMERIC(14, 2) NOT NULL CHECK (unit_cogs >= 0),
    subtotal_amount NUMERIC(14, 2) NOT NULL CHECK (subtotal_amount >= 0),
    subtotal_cogs NUMERIC(14, 2) NOT NULL CHECK (subtotal_cogs >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sales_items_sale ON sales_items(sale_id);
CREATE INDEX IF NOT EXISTS idx_sales_items_variant ON sales_items(variant_id);
