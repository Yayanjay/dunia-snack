# Dunia Snack ERP — Task Breakdown & Implementation Roadmap

**Reference:** [PRD.md](file:///Users/zayyanabdillah/project/software/dunia-snack-erp/PRD.md) | [AGENTS.md](file:///Users/zayyanabdillah/project/software/dunia-snack-erp/AGENTS.md)  
**Workflow Rule:** Whenever starting coding on any task, always spawn Antigravity to write and execute code.

---

## Task Summary Table

| Phase | Title | Primary Role | Status |
|---|---|---|---|
| **Phase 1** | Foundation & Master Data CRUD | Backend & Frontend | Completed |
| **Phase 2** | Costing Engine & Repackaging Batch | Backend & Frontend | Completed |
| **Phase 3** | Point-of-Sale (POS) & Checkout | Frontend & Backend | Completed |
| **Phase 4** | Inventory Control & Stock Audit | Backend & Frontend | Completed |
| **Phase 5** | Dashboard, Metrics & Reporting | Frontend & Backend | Completed |
| **Phase 6** | PWA Offline Shell, Hardening & Seed | Full Team | Completed |

---

## Phase 1: Foundation & Master Data CRUD

### T1.1 Project Scaffolding & Database Setup
- **Owner:** Backend Architect
- **Collaborator:** System Architect
- **Description:** Initialize Go API server (`backend/`) and Svelte PWA client (`frontend/`). Set up local PostgreSQL connection configuration, environment variables, and migration tooling (`golang-migrate` or `goose`).
- **Checklist:**
  - [x] Initialize `backend/` with `go mod init dunia-snack-erp/backend`
  - [x] Configure `chi` router or `net/http` server with healthcheck endpoint (`GET /api/health`)
  - [x] Setup `pgx/v5` connection pool with environment variable configuration (`DATABASE_URL`, `PORT`)
  - [x] Initialize `frontend/` with Svelte + Vite + Tailwind CSS
  - [x] Provide `docker-compose.yml` for local PostgreSQL

### T1.2 PostgreSQL Schema & Initial Migrations (Raw SQL)
- **Owner:** Backend Architect
- **Collaborator:** Security Specialist
- **Description:** Create initial migration files establishing master data tables: `products`, `product_variants`, `packaging_materials`, and `product_recipes`.
- **Checklist:**
  - [x] Migration `000001_create_products_and_recipes.up.sql` / `.down.sql`:
    - `products` (id, name, category, notes, is_active, created_at, updated_at)
    - `product_variants` (id, product_id, label, target_weight_grams, selling_price, min_stock_alert, current_stock, hpp_last, is_active)
    - `packaging_materials` (id, name, unit, unit_cost, stock_quantity, is_active)
    - `product_recipes` (variant_id, material_id, quantity)
  - [x] Ensure `NUMERIC(14,2)` for monetary values, `NUMERIC(12,2)` for weights, and proper foreign key cascades
  - [x] Migration `000002_seed_initial_catalog.up.sql` (3 snacks × 2 variants = 6 SKUs)
  - [x] Security audit: verify indexes and constraints

### T1.3 Master Data APIs (Products & Variants)
- **Owner:** Backend Architect
- **Collaborator:** Security Specialist
- **Description:** Implement REST endpoints for managing products and product packaging variants.
- **Checklist:**
  - [x] `GET /api/products` (list active and inactive snacks)
  - [x] `POST /api/products` (create product)
  - [x] `PATCH /api/products/{id}` (update details / soft-delete `is_active=false`)
  - [x] `GET /api/variants` & `POST /api/variants` (create variant with target weight & selling price)
  - [x] `PATCH /api/variants/{id}` (update variant details)
  - [x] Enforce parameterized raw SQL (`$1, $2`) using `shopspring/decimal` for money

### T1.4 Master Data APIs (Packaging Materials & Recipes)
- **Owner:** Backend Architect
- **Description:** Implement endpoints to manage packaging items (pouches, stickers, silica gel) and link BOM recipes to variants.
- **Checklist:**
  - [x] `GET /api/packaging-materials` & `POST /api/packaging-materials`
  - [x] `PATCH /api/packaging-materials/{id}` (update unit cost and physical stock)
  - [x] `PUT /api/variants/{id}/recipe` (atomic recipe replacement transaction)
  - [x] Recipe validation: prevent negative material quantities

### T1.5 Master Data Management UI
- **Owner:** Frontend Developer
- **Description:** Build responsive Svelte management screens for snacks, variants, and packaging materials.
- **Checklist:**
  - [x] Product & Variant list with stock pills and target weights
  - [x] Modal/form to add new snack line and packaging variant
  - [x] Packaging materials tab displaying physical stock and unit cost
  - [x] Mobile bottom navigation bar and header with Prive quick action

---

## Phase 2: Costing Engine & Repackaging Batch

### T2.1 Bulk Purchase Tracking
- **Owner:** Backend Architect
- **Description:** Implement bulk raw snack purchase recording with automatic `cost_per_gram` calculation.
- **Checklist:**
  - [x] Database migration for `raw_bulk_lots` (id, product_id, purchase_date, gross_weight_grams, remaining_weight_grams, total_cost, cost_per_gram, vendor_note)
  - [x] `cost_per_gram` calculated as `total_cost / gross_weight_grams` (`NUMERIC(14,6)`)
  - [x] `POST /api/bulk-purchases` and `GET /api/bulk-purchases` (filter available lots with `remaining_weight_grams > 0` and standard pagination)

### T2.2 Atomic Repackaging Engine & HPP Snapshot
- **Owner:** Backend Architect
- **Collaborator:** Security Specialist
- **Description:** Implement atomic transaction for repackaging session. Deducts bulk raw material and packaging materials, calculates exact unit HPP (absorbing waste), creates output records, and increments variant stock.
- **Checklist:**
  - [x] Database migration for `repacking_batches`, `repacking_outputs`, and `stock_adjustments`
  - [x] Transactional logic:
    1. Lock bulk purchase lot `FOR UPDATE` and verify `remaining_weight_grams >= weight_used`
    2. Lock packaging materials `FOR UPDATE` and verify stock for batch BOM
    3. Calculate:
       - `snack_cost = (weight_used - waste_weight - owner_tasting_weight) * cost_per_gram`
       - `waste_cost = waste_weight * cost_per_gram`
       - `packaging_cost = Σ(material.unit_cost * recipe.qty)`
       - `HPP_unit = (snack_cost + waste_cost + packaging_cost) / units_produced`
    4. Deduct bulk lot `remaining_weight_grams`
    5. Deduct packaging stock
    6. Increment variant `current_stock` and snapshot `hpp_last`
    7. Record owner tasting as `OWNER_CONSUMPTION` inventory adjustment if `> 0`
  - [x] `POST /api/repacking` & `GET /api/repacking` (with `/repackaging` aliases) endpoints

### T2.3 Repackaging UI Wizard
- **Owner:** Frontend Developer
- **Description:** Build intuitive mobile-friendly repacking wizard for recording sessions.
- **Checklist:**
  - [x] Step 1: Select snack & bulk lot (display available weight)
  - [x] Step 2: Enter weight used, waste/crumbs weight, and owner tasting weight
  - [x] Step 3: Enter pack output quantity per variant
  - [x] Step 4: Real-time calculation preview (computed HPP per pack, margin against selling price, packaging items required)
  - [x] Step 5: Submit batch with validation error handling

---

## Phase 3: Point-of-Sale (POS) & Checkout

### T3.1 Sales Schema & Atomic Checkout Engine
- **Owner:** Backend Architect
- **Collaborator:** Security Specialist
- **Description:** Implement high-speed atomic checkout endpoint with stock deduction and COGS snapshotting.
- **Checklist:**
  - [x] Database migration for `sales_transactions` and `sales_items`:
    - `sales_transactions` (id, sale_time, total_amount, total_cogs, payment_method, notes, is_void, void_reason, voided_at, idempotency_key)
    - `sales_items` (id, sale_id, variant_id, quantity, unit_price, unit_cogs, subtotal_amount, subtotal_cogs)
  - [x] Transactional checkout (`POST /api/sales`):
    - Lock variants `FOR UPDATE` in canonical sorted order
    - Verify stock: return `409 Conflict` if insufficient stock
    - Snapshot current `hpp_last` into `sales_items.unit_cogs`
    - Decrement `variant.current_stock`
    - Support idempotency key header (`Idempotency-Key`) to prevent duplicate charge on double-tap
  - [x] Same-day void endpoint (`POST /api/sales/{id}/void`):
    - Verify sale is from current calendar day
    - Restore variant stock
    - Flag `is_void = true` and log reason

### T3.2 Mobile POS Interface (<5s Workflow)
- **Owner:** Frontend Developer
- **Description:** Build fast, touch-friendly mobile POS grid optimized for single-hand desk operation.
- **Checklist:**
  - [x] Grid of active snack variants with stock badge and price (`PosView.svelte`)
  - [x] Visual indicator for low-stock variants
  - [x] One-tap add to cart, quick `+ / -` quantity controls
  - [x] Big bottom action button with total amount and floating cart drawer
  - [x] Payment method selector modal (`CASH`, `QRIS`, `TRANSFER`) + optional quick note
  - [x] Sound/haptic feedback and clear confirmation screen
  - [x] Honesty-store bulk logging shortcut (single checkout for multiple packs collected at end of day)
  - [x] Today's sales history list with 1-tap Void reversal

---

## Phase 4: Inventory Control & Stock Audit

### T4.1 Inventory Adjustments (Owner Prive & Damage)
- **Owner:** Backend Architect
- **Description:** Provide endpoints for recording owner snacking (prive) and damaged/spoiled packs at HPP.
- **Checklist:**
  - [x] Database migration for `stock_adjustments`:
    - (id, variant_id, bulk_lot_id, adjustment_type, quantity, cost_amount, notes, created_at)
    - Types: `OWNER_CONSUMPTION`, `WASTE_DAMAGE`, `AUDIT_SHRINKAGE`, `AUDIT_SURPLUS`
  - [x] `POST /api/stock-adjustments`:
    - Atomically decrement variant stock
    - Record total cost = `qty * variant.hpp_last`
  - [x] `GET /api/stock-adjustments` (paginated audit trail)

### T4.2 Stock Audit / Opname Engine
- **Owner:** Backend Architect
- **Collaborator:** Security Specialist
- **Description:** Endpoints to submit physical inventory counts, calculate shrinkage or surplus, and reconcile desk stock.
- **Checklist:**
  - [x] Migration for `stock_opnames` and `stock_opname_items` (`000005_create_stock_opnames.up.sql`)
  - [x] `POST /api/stock-opnames`:
    - Input: physical count per variant
    - Canonical sorted lock acquisition
    - System calculates `delta = physical_count - expected_stock`
    - If `delta < 0` (missing packs): create `AUDIT_SHRINKAGE` adjustment at HPP
    - If `delta > 0` (surplus): create `AUDIT_SURPLUS` adjustment
    - Set `variant.current_stock = physical_count`
  - [x] `GET /api/stock-opnames` (historical opname audit log)

### T4.3 Stock Audit & Adjustment Mobile UI
- **Owner:** Frontend Developer
- **Description:** Rapid physical stock count screen and quick-action drawer for owner snacking.
- **Checklist:**
  - [x] "Owner Snacking" quick drawer & Prive form (`InventoryView.svelte`)
  - [x] Stock Opname page: list all variants with expected count and numeric stepper input for physical count
  - [x] Real-time variance summary showing shrinkage variance (units & IDR value) before final confirmation
  - [x] History of past opname audits

---

## Phase 5: Dashboard, Metrics & Reporting

### T5.1 Financial & Inventory Reporting Service
- **Owner:** Backend Architect
- **Description:** Implement aggregated queries in raw SQL for revenue, COGS, gross margin, loss breakdown, and stock valuation.
- **Checklist:**
  - [x] `GET /api/dashboard/summary?from=&to=`:
    - Revenue (`Σ sales_items.subtotal_amount`)
    - COGS (`Σ sales_items.subtotal_cogs`)
    - Gross Profit (`Revenue - COGS`)
    - Losses breakdown (Owner bulk tasting + Owner snacking + Waste + Shrinkage)
    - Net Profit (`Gross Profit - Total Losses`)
    - Current Desk Inventory Value (`Σ stock * hpp_last`)
  - [x] `GET /api/dashboard/best-sellers?from=&to=` (ranked by volume and margin)
  - [x] `GET /api/dashboard/low-stock` (`current_stock <= min_stock_alert`)

### T5.2 Executive Dashboard UI
- **Owner:** Frontend Developer
- **Description:** Clean, high-contrast mobile dashboard showing business health at a glance.
- **Checklist:**
  - [x] Period filter toggle: Hari Ini / 7 Hari / Bulan Ini / Semua (`DashboardView.svelte`)
  - [x] KPI summary cards: Revenue, Gross Profit, Total Loss, Net Profit, Nilai Stok Meja
  - [x] Loss breakdown card (Prive vs Shrinkage vs Waste)
  - [x] Top-selling SKUs leaderboard
  - [x] Low-stock notification banner with quick repacking action link
  - [x] Quick shortcuts to POS, Repack, and Opname

---

## Phase 6: PWA Offline Shell, Hardening & Seed

### T6.1 PWA Configuration & Offline App Shell
- **Owner:** Frontend Developer
- **Description:** Configure service worker and web manifest for mobile home screen installation.
- **Checklist:**
  - [x] `manifest.json` with app icons, theme color `#D97706`, standalone display mode
  - [x] Service worker `sw.js` for app shell precaching and offline network fallback
  - [x] Offline alert banner when network is disconnected in `App.svelte`

### T6.2 Security Audit & Input Hardening
- **Owner:** Security Specialist
- **Description:** Full defensive review of backend endpoints and raw SQL queries.
- **Checklist:**
  - [x] Verify 100% parameterization on all raw SQL statements
  - [x] Concurrency deadlock prevention via canonical sorted lock ordering (`ORDER BY id ASC FOR UPDATE`)
  - [x] Enforce request payload size limits (`http.MaxBytesReader` 1MB) and strict schema validation
  - [x] CORS hardening against wildcard origins with credentials
  - [x] Verify sensitive configuration is restricted to environment variables

### T6.3 Initial Seed Data & Verification
- **Owner:** System Architect
- **Collaborator:** Backend Architect
- **Description:** Seed the initial catalog (3 snack types × 2 package variants = 6 SKUs) and verify end-to-end flow.
- **Checklist:**
  - [x] Seed migration script `000002_seed_initial_catalog.up.sql`:
    - 3 Snack types (Makaroni Pedas, Keripik Kaca, Basreng)
    - 2 Variants each: Small (50g) and Regular (100g)
    - Standard packaging materials: Standing pouch (Small/Regular), brand sticker, silica gel
  - [x] End-to-end verification scenario:
    - Purchase bulk -> Repack -> Check HPP -> Sell via POS -> Take owner snack -> Run audit
    - Unit tests passing (`TestHPPFormula`, `TestSalesMath`, `TestSameDayVoidRule`, `TestOpnameDiscrepancyMath`)
    - Frontend PWA bundle compiles cleanly (`dist/` built in 606ms)
    - Purchase bulk -> Repack -> Check HPP -> Sell via POS -> Take owner snack -> Run audit
