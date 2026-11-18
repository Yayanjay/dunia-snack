-- Migration 000001: Create products, variants, packaging materials, and recipes
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. Products (Master snack catalog line, e.g. "Makaroni Pedas Daun Jeruk")
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL UNIQUE,
    category VARCHAR(50) NOT NULL,
    notes TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Product Variants (Finished sellable packs on desk, e.g. "Small 50g", "Regular 100g")
CREATE TABLE IF NOT EXISTS product_variants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    label VARCHAR(50) NOT NULL,
    target_weight_grams NUMERIC(12, 2) NOT NULL CHECK (target_weight_grams > 0),
    selling_price NUMERIC(14, 2) NOT NULL CHECK (selling_price >= 0),
    current_stock INTEGER NOT NULL DEFAULT 0 CHECK (current_stock >= 0),
    hpp_last NUMERIC(14, 2) NOT NULL DEFAULT 0.00 CHECK (hpp_last >= 0),
    min_stock_alert INTEGER NOT NULL DEFAULT 5 CHECK (min_stock_alert >= 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_product_variant_label UNIQUE (product_id, label)
);
CREATE INDEX IF NOT EXISTS idx_product_variants_active ON product_variants(is_active) WHERE is_active IS TRUE;

-- 3. Packaging Materials (Pouches, stickers, silica gel)
CREATE TABLE IF NOT EXISTS packaging_materials (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL UNIQUE,
    unit VARCHAR(20) NOT NULL DEFAULT 'pcs',
    unit_cost NUMERIC(14, 2) NOT NULL DEFAULT 0.00 CHECK (unit_cost >= 0),
    stock_quantity INTEGER NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. Product Recipes (Packaging Bill of Materials per retail variant pack)
CREATE TABLE IF NOT EXISTS product_recipes (
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    material_id UUID NOT NULL REFERENCES packaging_materials(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (variant_id, material_id)
);
