-- Migration 000002: Seed initial catalog (3 snacks × 2 variants = 6 SKUs)

-- 1. Packaging Materials & Repack Supplies
INSERT INTO packaging_materials (id, name, unit, unit_cost, stock_quantity, is_active)
VALUES 
    ('a0000000-0000-0000-0000-000000000001', 'Standing Pouch 9x15 (Small)', 'pcs', 350.00, 0, true),
    ('a0000000-0000-0000-0000-000000000002', 'Standing Pouch 12x20 (Regular)', 'pcs', 550.00, 0, true),
    ('a0000000-0000-0000-0000-000000000003', 'Label Kertas', 'pcs', 150.00, 0, true),
    ('a0000000-0000-0000-0000-000000000005', 'Sarung Tangan Plastik', 'pasang', 250.00, 0, true)
ON CONFLICT (name) DO NOTHING;

-- 2. Products
INSERT INTO products (id, name, category, notes, is_active)
VALUES
    ('b0000000-0000-0000-0000-000000000001', 'Basreng Pedas Daun Jeruk', 'Basreng', 'Supplier: Basreng Barokah (TikTok Shop)', true),
    ('b0000000-0000-0000-0000-000000000002', 'Chiki Stick Jagung Bakar', 'Chiki Stick', 'Supplier: pedessedep_mlg (Shopee)', true),
    ('b0000000-0000-0000-0000-000000000003', 'Kripik Singkong Bumbu Rujak', 'Keripik Singkong', 'Supplier: Snack Mutiara Abadi (Shopee)', true)
ON CONFLICT (name) DO NOTHING;

-- 3. Product Variants (6 SKUs)
INSERT INTO product_variants (id, product_id, label, target_weight_grams, selling_price, current_stock, hpp_last, min_stock_alert, is_active)
VALUES
    -- Basreng Pedas Daun Jeruk
    ('c0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'Small 50g', 50.00, 5000.00, 0, 2500.00, 5, true),
    ('c0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000001', 'Regular 100g', 100.00, 10000.00, 0, 5000.00, 5, true),
    -- Chiki Stick Jagung Bakar
    ('c0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000002', 'Small 50g', 50.00, 5000.00, 0, 2500.00, 5, true),
    ('c0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', 'Regular 100g', 100.00, 10000.00, 0, 5000.00, 5, true),
    -- Kripik Singkong Bumbu Rujak
    ('c0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000003', 'Small 50g', 50.00, 6000.00, 0, 3000.00, 5, true),
    ('c0000000-0000-0000-0000-000000000006', 'b0000000-0000-0000-0000-000000000003', 'Regular 100g', 100.00, 12000.00, 0, 6000.00, 5, true)
ON CONFLICT (product_id, label) DO NOTHING;

-- 4. Product Recipes (BOM: Pouch + Label Kertas per unit)
-- Small variants: 9x15 Pouch (1 pcs) + Label Kertas (1 pcs)
INSERT INTO product_recipes (variant_id, material_id, quantity)
VALUES
    ('c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 1),
    ('c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000003', 1),
    ('c0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001', 1),
    ('c0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000003', 1),
    ('c0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000001', 1),
    ('c0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000003', 1)
ON CONFLICT (variant_id, material_id) DO NOTHING;

-- Regular variants: 12x20 Pouch (1 pcs) + Label Kertas (1 pcs)
INSERT INTO product_recipes (variant_id, material_id, quantity)
VALUES
    ('c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000002', 1),
    ('c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003', 1),
    ('c0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000002', 1),
    ('c0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000003', 1),
    ('c0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000002', 1),
    ('c0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000003', 1)
ON CONFLICT (variant_id, material_id) DO NOTHING;
