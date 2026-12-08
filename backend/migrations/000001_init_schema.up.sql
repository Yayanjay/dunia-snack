-- Migration 000001: SQLite v2.1 Schema (13 Tables, Zero Float / Zero REAL)

-- 1. Master Snack
CREATE TABLE IF NOT EXISTS products (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    category   TEXT NOT NULL,
    notes      TEXT NOT NULL DEFAULT '',
    is_active  INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- 2. Varian Pack Siap Jual (SKU)
CREATE TABLE IF NOT EXISTS product_variants (
    id                  TEXT PRIMARY KEY,
    product_id          TEXT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    label               TEXT NOT NULL,
    target_weight_grams INTEGER NOT NULL CHECK (target_weight_grams > 0),
    selling_price       INTEGER NOT NULL CHECK (selling_price > 0),
    hpp_avg             INTEGER NOT NULL DEFAULT 0 CHECK (hpp_avg >= 0),
    hpp_last            INTEGER NOT NULL DEFAULT 0 CHECK (hpp_last >= 0),
    current_stock       INTEGER NOT NULL DEFAULT 0 CHECK (current_stock >= 0),
    min_stock_alert     INTEGER NOT NULL DEFAULT 5 CHECK (min_stock_alert >= 0),
    is_active           INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at          TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at          TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    CONSTRAINT uq_product_variant_label UNIQUE (product_id, label)
);
CREATE INDEX IF NOT EXISTS idx_variants_active ON product_variants(is_active) WHERE is_active = 1;
CREATE INDEX IF NOT EXISTS idx_variants_product ON product_variants(product_id);

-- 3. Bahan Kemasan (Pouch, Stiker, Silica Gel)
CREATE TABLE IF NOT EXISTS packaging_materials (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL UNIQUE,
    unit            TEXT NOT NULL DEFAULT 'pcs',
    avg_unit_cost   TEXT NOT NULL DEFAULT '0.00',
    current_stock   INTEGER NOT NULL DEFAULT 0 CHECK (current_stock >= 0),
    min_stock_alert INTEGER NOT NULL DEFAULT 20 CHECK (min_stock_alert >= 0),
    is_active       INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- 4. Resep Kemasan per Varian (BOM)
CREATE TABLE IF NOT EXISTS variant_packaging_bom (
    variant_id  TEXT NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    material_id TEXT NOT NULL REFERENCES packaging_materials(id) ON DELETE RESTRICT,
    quantity    INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (variant_id, material_id)
);

-- 5. Kulakan Karung Curah (Mendukung Multi-Pack e.g. 3 x 1kg atau 5 x 1kg)
CREATE TABLE IF NOT EXISTS bulk_purchases (
    id                     TEXT PRIMARY KEY,
    product_id             TEXT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    purchase_date          TEXT NOT NULL DEFAULT (date('now')),
    pack_weight_grams      INTEGER NOT NULL CHECK (pack_weight_grams > 0),
    pack_qty               INTEGER NOT NULL DEFAULT 1 CHECK (pack_qty > 0),
    unit_pack_price        INTEGER NOT NULL CHECK (unit_pack_price >= 0),
    shipping_cost          INTEGER NOT NULL DEFAULT 0 CHECK (shipping_cost >= 0),
    gross_weight_grams     INTEGER NOT NULL CHECK (gross_weight_grams = pack_weight_grams * pack_qty),
    remaining_weight_grams INTEGER NOT NULL CHECK (remaining_weight_grams >= 0 AND remaining_weight_grams <= gross_weight_grams),
    total_cost             INTEGER NOT NULL CHECK (total_cost = (unit_pack_price * pack_qty) + shipping_cost AND total_cost > 0),
    cost_per_gram          TEXT NOT NULL,
    vendor_notes           TEXT NOT NULL DEFAULT '',
    created_at             TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_bulk_purchases_remaining
    ON bulk_purchases(product_id, remaining_weight_grams) WHERE remaining_weight_grams > 0;
CREATE INDEX IF NOT EXISTS idx_bulk_purchases_date ON bulk_purchases(purchase_date);

-- 6. Kulakan Bahan Kemasan
CREATE TABLE IF NOT EXISTS packaging_purchases (
    id             TEXT PRIMARY KEY,
    material_id    TEXT NOT NULL REFERENCES packaging_materials(id) ON DELETE RESTRICT,
    purchase_date  TEXT NOT NULL DEFAULT (date('now')),
    quantity_added INTEGER NOT NULL CHECK (quantity_added > 0),
    total_cost     INTEGER NOT NULL CHECK (total_cost >= 0),
    unit_cost      TEXT NOT NULL,
    vendor_notes   TEXT NOT NULL DEFAULT '',
    created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_pkg_purchases_date ON packaging_purchases(purchase_date);

-- 7. Sesi Repacking (Pre-Jualan)
CREATE TABLE IF NOT EXISTS repacking_batches (
    id                   TEXT PRIMARY KEY,
    bulk_purchase_id     TEXT NOT NULL REFERENCES bulk_purchases(id) ON DELETE RESTRICT,
    batch_at             TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    weight_used_grams    INTEGER NOT NULL CHECK (weight_used_grams > 0),
    waste_weight_grams   INTEGER NOT NULL DEFAULT 0 CHECK (waste_weight_grams >= 0),
    owner_tasting_grams  INTEGER NOT NULL DEFAULT 0 CHECK (owner_tasting_grams >= 0),
    total_packaging_cost INTEGER NOT NULL DEFAULT 0 CHECK (total_packaging_cost >= 0),
    total_batch_cost     INTEGER NOT NULL CHECK (total_batch_cost >= 0),
    notes                TEXT NOT NULL DEFAULT '',
    created_at           TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    CONSTRAINT chk_repack_weights CHECK (waste_weight_grams + owner_tasting_grams < weight_used_grams)
);
CREATE INDEX IF NOT EXISTS idx_repack_batches_at ON repacking_batches(batch_at);

-- 8. Output Varian per Sesi Repacking
CREATE TABLE IF NOT EXISTS repacking_outputs (
    id             TEXT PRIMARY KEY,
    batch_id       TEXT NOT NULL REFERENCES repacking_batches(id) ON DELETE CASCADE,
    variant_id     TEXT NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    units_produced INTEGER NOT NULL CHECK (units_produced > 0),
    unit_hpp       INTEGER NOT NULL CHECK (unit_hpp >= 0),
    CONSTRAINT uq_repack_batch_variant UNIQUE (batch_id, variant_id)
);

-- 9. Penjualan (Kasir Langsung & Meja Kejujuran)
CREATE TABLE IF NOT EXISTS sales (
    id              TEXT PRIMARY KEY,
    sold_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    sale_channel    TEXT NOT NULL DEFAULT 'DIRECT' CHECK (sale_channel IN ('DIRECT', 'HONESTY_BOX')),
    payment_method  TEXT NOT NULL CHECK (payment_method IN ('CASH', 'QRIS', 'TRANSFER')),
    total_amount    INTEGER NOT NULL CHECK (total_amount >= 0),
    total_cogs      INTEGER NOT NULL DEFAULT 0 CHECK (total_cogs >= 0),
    gross_profit    INTEGER NOT NULL DEFAULT 0,
    notes           TEXT NOT NULL DEFAULT '',
    is_void         INTEGER NOT NULL DEFAULT 0 CHECK (is_void IN (0, 1)),
    voided_at       TEXT,
    void_reason     TEXT,
    idempotency_key TEXT UNIQUE,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_sales_sold_at ON sales(sold_at) WHERE is_void = 0;

-- 10. Detail Item Terjual (Snapshot HPP Historis)
CREATE TABLE IF NOT EXISTS sale_items (
    id              TEXT PRIMARY KEY,
    sale_id         TEXT NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    variant_id      TEXT NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    quantity        INTEGER NOT NULL CHECK (quantity > 0),
    unit_price      INTEGER NOT NULL CHECK (unit_price >= 0),
    unit_cost       INTEGER NOT NULL CHECK (unit_cost >= 0),
    subtotal_amount INTEGER NOT NULL CHECK (subtotal_amount >= 0),
    subtotal_cogs   INTEGER NOT NULL CHECK (subtotal_cogs >= 0)
);
CREATE INDEX IF NOT EXISTS idx_sale_items_sale ON sale_items(sale_id);
CREATE INDEX IF NOT EXISTS idx_sale_items_variant ON sale_items(variant_id);

-- 11. Sesi Tutup Meja / Stock Opname
CREATE TABLE IF NOT EXISTS stock_opnames (
    id                    TEXT PRIMARY KEY,
    opname_date           TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    honesty_sale_id       TEXT REFERENCES sales(id) ON DELETE SET NULL,
    total_honesty_revenue INTEGER NOT NULL DEFAULT 0 CHECK (total_honesty_revenue >= 0),
    total_shrinkage_cost  INTEGER NOT NULL DEFAULT 0 CHECK (total_shrinkage_cost >= 0),
    total_surplus_cost    INTEGER NOT NULL DEFAULT 0 CHECK (total_surplus_cost >= 0),
    notes                 TEXT NOT NULL DEFAULT '',
    created_at            TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_stock_opnames_date ON stock_opnames(opname_date);

-- 12. Detail Hitungan Fisik & Split Kejujuran
CREATE TABLE IF NOT EXISTS stock_opname_items (
    id               TEXT PRIMARY KEY,
    opname_id        TEXT NOT NULL REFERENCES stock_opnames(id) ON DELETE CASCADE,
    variant_id       TEXT NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    system_stock     INTEGER NOT NULL CHECK (system_stock >= 0),
    physical_count   INTEGER NOT NULL CHECK (physical_count >= 0),
    honesty_sold_qty INTEGER NOT NULL DEFAULT 0 CHECK (honesty_sold_qty >= 0),
    variance_qty     INTEGER NOT NULL,
    unit_cost        INTEGER NOT NULL CHECK (unit_cost >= 0),
    discrepancy_cost INTEGER NOT NULL DEFAULT 0 CHECK (discrepancy_cost >= 0),
    CONSTRAINT chk_honesty_le_missing CHECK (
        honesty_sold_qty = 0 OR honesty_sold_qty <= (system_stock - physical_count)
    )
);

-- 13. Ledger Penyesuaian Stok & Kerugian (Single Source of Truth untuk Loss & Void)
CREATE TABLE IF NOT EXISTS stock_adjustments (
    id               TEXT PRIMARY KEY,
    variant_id       TEXT REFERENCES product_variants(id) ON DELETE RESTRICT,
    bulk_purchase_id TEXT REFERENCES bulk_purchases(id) ON DELETE RESTRICT,
    adjustment_type  TEXT NOT NULL CHECK (adjustment_type IN (
        'OWNER_CONSUMPTION', 'WASTE_DAMAGE', 'AUDIT_SHRINKAGE', 'AUDIT_SURPLUS', 'SALE_VOID'
    )),
    quantity_change  INTEGER NOT NULL,
    unit_label       TEXT NOT NULL CHECK (unit_label IN ('pack', 'gram')),
    cost_amount      INTEGER NOT NULL CHECK (cost_amount >= 0),
    reference_id     TEXT,
    notes            TEXT NOT NULL DEFAULT '',
    created_at       TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    CONSTRAINT chk_adj_target CHECK (variant_id IS NOT NULL OR bulk_purchase_id IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS idx_stock_adjustments_created ON stock_adjustments(created_at);
CREATE INDEX IF NOT EXISTS idx_stock_adjustments_type ON stock_adjustments(adjustment_type);
