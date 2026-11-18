# Dunia Snack ERP — System Architecture & Design Specification

**Document Version:** 1.0  
**Status:** Approved for Implementation  
**Author:** System Architect  
**References:** [PRD.md](file:///Users/zayyanabdillah/project/software/dunia-snack-erp/PRD.md) | [AGENTS.md](file:///Users/zayyanabdillah/project/software/dunia-snack-erp/AGENTS.md) | [TASK.md](file:///Users/zayyanabdillah/project/software/dunia-snack-erp/TASK.md)

---

## 1. System Topology & Architecture

Dunia Snack ERP is architected as a lightweight, single-tenant, mobile-first Web Application / PWA backed by a single-binary Go REST API and PostgreSQL.

```mermaid
flowchart TB
    subgraph Client["Frontend Client (Mobile PWA)"]
        UI["Svelte SPA (Vite + Tailwind CSS)"]
        SW["Service Worker (Vite PWA / Cache-First App Shell)"]
        Storage["Local Cache / Idempotency Queue"]
        UI <--> SW
        UI <--> Storage
    end

    subgraph Server["Backend Server (Go Single Binary)"]
        Router["HTTP Router (chi)"]
        AuthMid["Auth Middleware (PIN / Session Cookie)"]
        RateMid["Rate Limiter & Size Limit Middleware"]
        
        subgraph Domain["Application Services"]
            MasterSvc["Master Data Service"]
            RepackSvc["Repackaging & HPP Costing Engine"]
            SalesSvc["Sales & POS Checkout Engine"]
            AuditSvc["Inventory Audit & Adjustment Service"]
            ReportSvc["Reporting & Financial Aggregator"]
        end

        subgraph Repo["Data Access Layer (Raw SQL)"]
            PGX["pgx/v5 Connection Pool (Explicit Parameterized SQL)"]
        end

        Router --> RateMid --> AuthMid --> Domain
        MasterSvc --> PGX
        RepackSvc --> PGX
        SalesSvc --> PGX
        AuditSvc --> PGX
        ReportSvc --> PGX
    end

    subgraph Database["Relational Store"]
        Postgres[("PostgreSQL 16+<br/>ACID Transactions<br/>Row-Level Locks (FOR UPDATE)<br/>Strict CHECK Constraints")]
    end

    UI -->|"HTTPS / REST (JSON DTOs)"| Router
    PGX <-->|"TCP (Binary Protocol)"| Postgres
```

---

## 2. Database Schema & Data Modeling

### 2.1 Entity Relationship Diagram (ERD)

```mermaid
erDiagram
    PRODUCTS ||--o{ PRODUCT_VARIANTS : has
    PRODUCT_VARIANTS ||--o{ PRODUCT_RECIPES : defines
    PACKAGING_MATERIALS ||--o{ PRODUCT_RECIPES : used_in
    
    PRODUCTS ||--o{ RAW_BULK_LOTS : procured_as
    RAW_BULK_LOTS ||--o{ REPACKING_BATCHES : consumed_by
    REPACKING_BATCHES ||--o{ REPACKING_OUTPUTS : produces
    PRODUCT_VARIANTS ||--o{ REPACKING_OUTPUTS : targets
    
    SALES_TRANSACTIONS ||--o{ SALES_ITEMS : contains
    PRODUCT_VARIANTS ||--o{ SALES_ITEMS : sold_in
    
    PRODUCT_VARIANTS ||--o{ STOCK_ADJUSTMENTS : adjusted_by
    RAW_BULK_LOTS ||--o{ STOCK_ADJUSTMENTS : lot_adjusted
    
    STOCK_OPNAMES ||--o{ STOCK_OPNAME_ITEMS : details
    PRODUCT_VARIANTS ||--o{ STOCK_OPNAME_ITEMS : audited_in

    PRODUCTS {
        uuid id PK "Master Snack Product (e.g. Makaroni Pedas)"
        varchar name UK
        varchar category
        text notes
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    PRODUCT_VARIANTS {
        uuid id PK "Sellable Pack SKU (e.g. Small 50g)"
        uuid product_id FK
        varchar label
        numeric target_weight_grams
        numeric selling_price
        integer current_stock "Shelf count (CHECK >= 0)"
        numeric hpp_last "Latest cost per unit"
        integer min_stock_alert
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    PACKAGING_MATERIALS {
        uuid id PK "Packaging Supplies (Pouch, Sticker, Silica)"
        varchar name UK
        varchar unit
        numeric unit_cost
        integer stock_quantity "CHECK >= 0"
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    PRODUCT_RECIPES {
        uuid variant_id PK,FK "Packaging BOM per Pack"
        uuid material_id PK,FK
        integer quantity "CHECK > 0"
    }

    RAW_BULK_LOTS {
        uuid id PK "Procured Raw Bulk Lot (e.g. 5kg sack)"
        uuid product_id FK
        date purchase_date
        numeric gross_weight_grams
        numeric remaining_weight_grams "Available grams (CHECK >= 0)"
        numeric total_cost
        numeric cost_per_gram "NUMERIC(14,6)"
        text vendor_note
        timestamptz created_at
    }

    REPACKING_BATCHES {
        uuid id PK "Repacking Session Log"
        uuid bulk_lot_id FK
        timestamptz batch_date
        numeric weight_used_grams
        numeric waste_weight_grams
        numeric owner_tasting_grams
        numeric total_packaging_cost
        numeric total_batch_cost
        text notes
        timestamptz created_at
    }

    REPACKING_OUTPUTS {
        uuid id PK "Finished Packs Produced"
        uuid batch_id FK
        uuid variant_id FK
        integer units_produced "CHECK > 0"
        numeric unit_hpp "Computed cost per pack"
    }

    SALES_TRANSACTIONS {
        uuid id PK "Customer POS Receipt"
        timestamptz sale_time
        numeric total_amount
        numeric total_cogs
        varchar payment_method "CASH | QRIS | TRANSFER"
        text note
        boolean is_void
        timestamptz void_at
        text void_reason
        varchar idempotency_key UK
        timestamptz created_at
    }

    SALES_ITEMS {
        uuid id PK "Line Item in Sale"
        uuid sale_id FK
        uuid variant_id FK
        integer quantity "CHECK > 0"
        numeric unit_price
        numeric unit_cost "Snapshot HPP at sale time"
        numeric subtotal_amount
        numeric subtotal_cogs
    }

    STOCK_ADJUSTMENTS {
        uuid id PK "Traceable Losses & Prive Log"
        uuid variant_id FK "nullable"
        uuid bulk_lot_id FK "nullable"
        varchar adjustment_type "OWNER_CONSUMPTION | WASTE_DAMAGE | AUDIT_SHRINKAGE | AUDIT_SURPLUS"
        numeric quantity
        numeric cost_amount
        text notes
        timestamptz created_at
    }

    STOCK_OPNAMES {
        uuid id PK "Physical Audit Session"
        timestamptz audit_date
        text notes
        timestamptz created_at
    }

    STOCK_OPNAME_ITEMS {
        uuid id PK "Physical Count vs System Stock"
        uuid opname_id FK
        uuid variant_id FK
        integer expected_stock
        integer counted_stock
        integer delta "expected - counted"
        numeric unit_cost
        numeric delta_cost_amount
    }
```

### 2.2 Table Definitions & Defensive SQL Constraints

All tables are defined in PostgreSQL with strict data integrity rules, zero-cost indexing, and defensive `CHECK` constraints.

```sql
-- Extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. Products (Master snack catalog line, e.g. "Makaroni Pedas Daun Jeruk")
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL UNIQUE,
    category VARCHAR(50) NOT NULL,
    notes TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Product Variants (Finished sellable packs on desk, e.g. "Small 50g", "Regular 100g")
CREATE TABLE product_variants (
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
CREATE INDEX idx_product_variants_active ON product_variants(is_active) WHERE is_active IS TRUE;

-- 3. Packaging Materials (Pouches, stickers, silica gel)
CREATE TABLE packaging_materials (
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
CREATE TABLE product_recipes (
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    material_id UUID NOT NULL REFERENCES packaging_materials(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (variant_id, material_id)
);

-- 5. Raw Bulk Lots (Raw snack bulk sacks bought by weight, e.g. 5kg sack)
CREATE TABLE raw_bulk_lots (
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
CREATE INDEX idx_raw_bulk_lots_remaining ON raw_bulk_lots(product_id, remaining_weight_grams) 
WHERE remaining_weight_grams > 0;

-- 6. Repacking Batches (Session converting bulk raw material into retail packs)
CREATE TABLE repacking_batches (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    bulk_lot_id UUID NOT NULL REFERENCES raw_bulk_lots(id) ON DELETE RESTRICT,
    batch_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    weight_used_grams NUMERIC(12, 2) NOT NULL CHECK (weight_used_grams > 0),
    waste_weight_grams NUMERIC(12, 2) NOT NULL DEFAULT 0.00 CHECK (waste_weight_grams >= 0),
    owner_tasting_grams NUMERIC(12, 2) NOT NULL DEFAULT 0.00 CHECK (owner_tasting_grams >= 0),
    total_packaging_cost NUMERIC(14, 2) NOT NULL DEFAULT 0.00 CHECK (total_packaging_cost >= 0),
    total_batch_cost NUMERIC(14, 2) NOT NULL CHECK (total_batch_cost >= 0),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_batch_weights CHECK (waste_weight_grams + owner_tasting_grams <= weight_used_grams)
);

-- 7. Repacking Outputs (Finished retail packs created in the session + computed HPP)
CREATE TABLE repacking_outputs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    batch_id UUID NOT NULL REFERENCES repacking_batches(id) ON DELETE CASCADE,
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    units_produced INTEGER NOT NULL CHECK (units_produced > 0),
    unit_hpp NUMERIC(14, 2) NOT NULL CHECK (unit_hpp >= 0),
    CONSTRAINT uq_batch_variant_output UNIQUE (batch_id, variant_id)
);

-- 8. Sales Transactions (POS sale checkout receipts)
CREATE TABLE sales_transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sale_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    total_amount NUMERIC(14, 2) NOT NULL CHECK (total_amount >= 0),
    total_cogs NUMERIC(14, 2) NOT NULL DEFAULT 0.00 CHECK (total_cogs >= 0),
    payment_method VARCHAR(20) NOT NULL CHECK (payment_method IN ('CASH', 'QRIS', 'TRANSFER')),
    note TEXT,
    is_void BOOLEAN NOT NULL DEFAULT FALSE,
    void_at TIMESTAMPTZ,
    void_reason TEXT,
    idempotency_key VARCHAR(100) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_sales_transactions_time ON sales_transactions(sale_time);

-- 9. Sales Items (Line items for each pack sold with historical HPP snapshot)
CREATE TABLE sales_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sale_id UUID NOT NULL REFERENCES sales_transactions(id) ON DELETE CASCADE,
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(14, 2) NOT NULL CHECK (unit_price >= 0),
    unit_cost NUMERIC(14, 2) NOT NULL CHECK (unit_cost >= 0),
    subtotal_amount NUMERIC(14, 2) NOT NULL CHECK (subtotal_amount >= 0),
    subtotal_cogs NUMERIC(14, 2) NOT NULL CHECK (subtotal_cogs >= 0)
);
CREATE INDEX idx_sales_items_sale_id ON sales_items(sale_id);
CREATE INDEX idx_sales_items_variant_id ON sales_items(variant_id);

-- 10. Stock Adjustments (Traceable inventory write-offs: Owner prive, waste, shrinkage)
CREATE TABLE stock_adjustments (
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
CREATE INDEX idx_stock_adjustments_created ON stock_adjustments(created_at);

-- 11. Stock Opnames (Physical stock audit sessions at the desk)
CREATE TABLE stock_opnames (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    audit_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 12. Stock Opname Items (Audit item details: expected stock vs physical count)
CREATE TABLE stock_opname_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    opname_id UUID NOT NULL REFERENCES stock_opnames(id) ON DELETE CASCADE,
    variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    expected_stock INTEGER NOT NULL CHECK (expected_stock >= 0),
    counted_stock INTEGER NOT NULL CHECK (counted_stock >= 0),
    delta INTEGER NOT NULL, -- expected - counted (>0 shrinkage, <0 surplus)
    unit_cost NUMERIC(14, 2) NOT NULL CHECK (unit_cost >= 0),
    delta_cost_amount NUMERIC(14, 2) NOT NULL CHECK (delta_cost_amount >= 0)
);
```

---

## 3. Data Serialization & Standard API Envelopes

### 3.1 Base Response Format
Every API response adheres to a strict standard envelope where all successful payloads reside under the `"data"` key, accompanied by top-level HTTP metadata (`status_code`, `message`, `timestamp`).

#### Standard Success Response (Single Resource / Action)
```json
{
  "status_code": 200,
  "message": "Success",
  "timestamp": "2026-11-16T09:49:17Z",
  "data": {
    "id": "c1f7b02e-9d22-4bb3-a309-8d484e5b6f01",
    "name": "Makaroni Pedas Daun Jeruk",
    "category": "Makaroni",
    "is_active": true
  }
}
```

#### Standard Error Response
```json
{
  "status_code": 409,
  "message": "Insufficient stock for Basreng Pedas 100g (available: 2, requested: 5)",
  "timestamp": "2026-11-16T09:49:17Z",
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "details": {
      "variant_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
      "available": 2,
      "requested": 5
    }
  }
}
```

---

### 3.2 Pagination Specification

#### 3.2.1 Pagination Request Query Parameters
Endpoints returning collections support standard pagination parameters:
- `page` *(integer, optional, default: `1`, min: `1`)*: 1-indexed page number.
- `limit` *(integer, optional, default: `20`, min: `1`, max: `100`)*: Number of items per page.
- `sort_by` *(string, optional, default: `"created_at"`)*: Database column to sort by.
- `order` *(string, optional, default: `"desc"`)*: Sort direction (`"asc"` or `"desc"`).

Example:
`GET /api/sales?page=2&limit=15&sort_by=sale_time&order=desc`

#### 3.2.2 Paginated Response Format
For paginated responses, the top-level `"data"` object contains the collection under `"items"` and the metadata under a nested `"pagination"` object:

```json
{
  "status_code": 200,
  "message": "Success",
  "timestamp": "2026-11-16T09:49:17Z",
  "data": {
    "items": [
      {
        "id": "11f7b02e-9d22-4bb3-a309-8d484e5b6f07",
        "sale_time": "2026-11-16T10:15:30Z",
        "total_amount": 10000.00,
        "payment_method": "QRIS",
        "is_void": false
      }
    ],
    "pagination": {
      "page": 2,
      "limit": 15,
      "total_items": 42,
      "total_pages": 3,
      "has_next": true,
      "has_prev": true
    }
  }
}
```

#### Pagination Metadata Fields
| Field | Type | Description |
|---|---|---|
| `page` | `integer` | Current page number (1-based) |
| `limit` | `integer` | Requested items per page |
| `total_items` | `integer` | Total count of records matching filters |
| `total_pages` | `integer` | Total number of pages (`ceil(total_items / limit)`) |
| `has_next` | `boolean` | `true` if `page < total_pages` |
| `has_prev` | `boolean` | `true` if `page > 1` |

#### Paginated Endpoints in V1
1. `GET /api/sales`: Historical sales transactions and audit trail.
2. `GET /api/bulk-purchases`: Procurement bulk purchase lots.
3. `GET /api/repackaging`: Executed repackaging batch sessions.
4. `GET /api/adjustments`: Inventory adjustments (Owner Prive, Waste, Shrinkage).
5. `GET /api/audits`: Historical physical stock opname sessions.

---

### 3.3 Data Type & Numeric Rules
- **Monetary Values (IDR):** Emitted as standard numbers with 2 decimal places (e.g., `15000.00`) or formatted IDR strings on display (`Rp 15.000`). Backend internally binds to `shopspring/decimal.Decimal` to avoid float precision drift.
- **Weights (Grams):** Emitted as numbers with up to 2 decimal places (e.g., `1250.50`).
- **Dates & Timestamps:** ISO 8601 UTC strings (`YYYY-MM-DDTHH:mm:ssZ`).


---

## 4. API Endpoints & Request/Response DTOs

### 4.1 Authentication & Security Middleware
- `POST /api/auth/login`: Accepts `{ "pin": "123456" }`. On success, sets an HTTP-only session cookie `dunia_session` (`HttpOnly`, `SameSite=Lax`, `Secure` in prod, `Max-Age=2592000` / 30 days).
- `POST /api/auth/logout`: Clears session cookie.
- `GET /api/auth/me`: Validates session cookie, returns status `{ "authenticated": true }`.

### 4.2 Master Data APIs

#### `GET /api/snacks`
- Query Params: `?active_only=true|false`
- Response:
  ```json
  [
    {
      "id": "c1f7b02e-9d22-4bb3-a309-8d484e5b6f01",
      "name": "Makaroni Pedas Daun Jeruk",
      "category": "Makaroni",
      "notes": "Supplier Pak Agus Pasar Senen",
      "is_active": true,
      "variants_count": 2,
      "created_at": "2026-11-16T10:00:00Z"
    }
  ]
  ```

#### `POST /api/snacks`
- Request:
  ```json
  {
    "name": "Basreng Renyah",
    "category": "Basreng",
    "notes": "Pedas manis gurih"
  }
  ```

#### `GET /api/variants`
- Response:
  ```json
  [
    {
      "id": "e2f1b02e-9d22-4bb3-a309-8d484e5b6f02",
      "snack_id": "c1f7b02e-9d22-4bb3-a309-8d484e5b6f01",
      "snack_name": "Makaroni Pedas Daun Jeruk",
      "label": "Small 50g",
      "target_weight_grams": 50.0,
      "selling_price": 5000.0,
      "current_stock": 14,
      "hpp_last": 2850.0,
      "min_stock_alert": 5,
      "is_active": true,
      "recipe": [
        {
          "material_id": "a1f7b02e-9d22-4bb3-a309-8d484e5b6f03",
          "material_name": "Standing Pouch 9x15",
          "quantity": 1,
          "unit_cost": 350.0
        },
        {
          "material_id": "b1f7b02e-9d22-4bb3-a309-8d484e5b6f04",
          "material_name": "Stiker Logo Dunia Snack",
          "quantity": 1,
          "unit_cost": 150.0
        }
      ]
    }
  ]
  ```

#### `POST /api/variants`
- Request:
  ```json
  {
    "snack_id": "c1f7b02e-9d22-4bb3-a309-8d484e5b6f01",
    "label": "Regular 100g",
    "target_weight_grams": 100.0,
    "selling_price": 10000.0,
    "min_stock_alert": 5,
    "recipe": [
      { "material_id": "a1f7b02e-9d22-4bb3-a309-8d484e5b6f03", "quantity": 1 }
    ]
  }
  ```

### 4.3 Procurement & Repackaging APIs

#### `POST /api/bulk-purchases`
- Request:
  ```json
  {
    "snack_id": "c1f7b02e-9d22-4bb3-a309-8d484e5b6f01",
    "purchase_date": "2026-11-16",
    "gross_weight_grams": 5000.0,
    "total_cost": 150000.0,
    "vendor_note": "Grosir Pasar Induk"
  }
  ```
- Calculation: `cost_per_gram = 150000.0 / 5000.0 = 30.000000`

#### `POST /api/repackaging` (Atomic Batch Execution)
- Request:
  ```json
  {
    "bulk_purchase_id": "f3f7b02e-9d22-4bb3-a309-8d484e5b6f05",
    "weight_used_grams": 2000.0,
    "waste_weight_grams": 40.0,
    "owner_tasting_grams": 20.0,
    "outputs": [
      {
        "variant_id": "e2f1b02e-9d22-4bb3-a309-8d484e5b6f02",
        "units_produced": 38
      }
    ],
    "notes": "Repacking batch 1"
  }
  ```
- Response (201 Created):
  ```json
  {
    "batch_id": "d4f7b02e-9d22-4bb3-a309-8d484e5b6f06",
    "bulk_lot_remaining_grams": 3000.0,
    "outputs": [
      {
        "variant_id": "e2f1b02e-9d22-4bb3-a309-8d484e5b6f02",
        "variant_label": "Small 50g",
        "units_produced": 38,
        "calculated_unit_hpp": 2073.68,
        "new_stock": 52
      }
    ],
    "owner_tasting_adjustment_cost": 600.0
  }
  ```

### 4.4 Sales & POS Checkout APIs

#### `POST /api/sales` (Atomic POS Checkout)
- Headers: `X-Idempotency-Key: <uuid>` (optional but recommended)
- Request:
  ```json
  {
    "payment_method": "QRIS",
    "note": "Coworker - meja 4",
    "items": [
      {
        "variant_id": "e2f1b02e-9d22-4bb3-a309-8d484e5b6f02",
        "quantity": 2
      }
    ]
  }
  ```
- Response (201 Created):
  ```json
  {
    "sale_id": "11f7b02e-9d22-4bb3-a309-8d484e5b6f07",
    "sale_time": "2026-11-16T10:15:30Z",
    "payment_method": "QRIS",
    "total_amount": 10000.0,
    "total_cogs": 4147.36,
    "gross_profit": 5852.64,
    "items": [
      {
        "variant_id": "e2f1b02e-9d22-4bb3-a309-8d484e5b6f02",
        "quantity": 2,
        "unit_price": 5000.0,
        "unit_cost": 2073.68,
        "subtotal_amount": 10000.0,
        "subtotal_cogs": 4147.36
      }
    ]
  }
  ```

#### `POST /api/sales/{id}/void`
- Request:
  ```json
  {
    "reason": "Salah input jumlah packs"
  }
  ```

### 4.5 Adjustments, Audits & Dashboard APIs

#### `POST /api/adjustments` (Quick Owner Snacking / Damage)
- Request:
  ```json
  {
    "variant_id": "e2f1b02e-9d22-4bb3-a309-8d484e5b6f02",
    "adjustment_type": "OWNER_CONSUMPTION",
    "quantity": 1,
    "notes": "Snacking saat lembur"
  }
  ```

#### `POST /api/audits` (Stock Opname)
- Request:
  ```json
  {
    "notes": "Audit stok mingguan",
    "items": [
      {
        "variant_id": "e2f1b02e-9d22-4bb3-a309-8d484e5b6f02",
        "counted_stock": 10
      }
    ]
  }
  ```

#### `GET /api/dashboard/summary`
- Query Params: `?from=2026-11-01&to=2026-11-16`
- Response:
  ```json
  {
    "period": { "from": "2026-11-01", "to": "2026-11-16" },
    "revenue": 450000.0,
    "cogs": 210000.0,
    "gross_profit": 240000.0,
    "gross_margin_percent": 53.33,
    "losses": {
      "total_loss": 25000.0,
      "breakdown": {
        "owner_consumption": 15000.0,
        "waste_damage": 4000.0,
        "audit_shrinkage": 6000.0
      }
    },
    "net_profit": 215000.0,
    "inventory_valuation": 320000.0
  }
  ```

---

## 5. Critical Transaction Sequence Diagrams

### 5.1 Atomic Repackaging & HPP Costing Execution

```mermaid
sequenceDiagram
    autonumber
    actor Owner as Owner (PWA)
    participant API as Repackaging Handler
    participant Svc as Costing Service
    participant DB as PostgreSQL (Transaction)

    Owner->>API: POST /api/repackaging (lot_id, weight_used, waste, tasting, outputs)
    API->>Svc: ExecuteRepackagingBatch(ctx, req)
    Svc->>DB: BEGIN TRANSACTION (ISOLATION LEVEL READ COMMITTED)
    
    Note over Svc,DB: 1. Pessimistic Lock on Bulk Purchase Lot
    Svc->>DB: SELECT * FROM raw_bulk_lots WHERE id = $1 FOR UPDATE
    DB-->>Svc: lot (remaining_weight_grams = 4000g, cost_per_gram = 30.00)
    
    alt Insufficient Weight (weight_used > remaining)
        Svc-->>API: ErrInsufficientBulkWeight (409 Conflict)
        API-->>Owner: 409 Conflict: Available bulk weight exceeded
    end

    Note over Svc,DB: 2. Pessimistic Lock & Validate Packaging Stock
    Svc->>DB: SELECT material_id, stock_quantity, unit_cost FROM packaging_materials WHERE id IN (...) FOR UPDATE
    DB-->>Svc: materials list
    
    alt Insufficient Packaging Material Stock
        Svc-->>API: ErrInsufficientPackagingStock (409 Conflict)
        API-->>Owner: 409 Conflict: Out of pouches/stickers
    end

    Note over Svc: 3. Compute HPP & Cost Allocations
    Note over Svc: snack_cost = (weight_used - waste - tasting) * cost_per_gram<br/>waste_cost = waste * cost_per_gram<br/>packaging_cost = Σ(unit_cost * qty)<br/>total_cost = snack_cost + waste_cost + packaging_cost<br/>unit_hpp = total_cost / total_units_produced

    Note over Svc,DB: 4. Write Repacking Records
    Svc->>DB: INSERT INTO repacking_batches (...) RETURNING id
    Svc->>DB: INSERT INTO repacking_outputs (batch_id, variant_id, units_produced, unit_hpp)

    Note over Svc,DB: 5. Decrement Bulk Lot & Packaging Stock
    Svc->>DB: UPDATE raw_bulk_lots SET remaining_weight_grams = remaining_weight_grams - $1 WHERE id = $2
    Svc->>DB: UPDATE packaging_materials SET stock_quantity = stock_quantity - $1 WHERE id = $2

    Note over Svc,DB: 6. Increment Variant Stock & Update HPP
    Svc->>DB: UPDATE product_variants SET current_stock = current_stock + $1, hpp_last = $2, updated_at = NOW() WHERE id = $3

    opt Owner Tasting > 0
        Note over Svc,DB: 7. Record Owner Tasting as Prive Adjustment
        Svc->>DB: INSERT INTO stock_adjustments (bulk_lot_id, adjustment_type, quantity, cost_amount, notes) VALUES ($1, 'OWNER_CONSUMPTION', tasting_grams, tasting_cost, 'Tasting during repacking')
    end

    Svc->>DB: COMMIT TRANSACTION
    DB-->>Svc: Transaction Committed
    Svc-->>API: Batch Result (outputs, new stock, unit HPP)
    API-->>Owner: 201 Created (Batch details & HPP)
```

---

### 5.2 Atomic POS Checkout Execution

```mermaid
sequenceDiagram
    autonumber
    actor Owner as Owner (PWA)
    participant API as Sales Handler
    participant Svc as Sales Service
    participant DB as PostgreSQL (Transaction)

    Owner->>API: POST /api/sales (items: [{variant_id, qty}], payment_method, note)<br/>Header: X-Idempotency-Key
    API->>Svc: ExecuteCheckout(ctx, req)
    
    opt Idempotency Key Provided
        Svc->>DB: SELECT id, total_amount FROM sales_transactions WHERE idempotency_key = $1
        alt Key Already Exists
            DB-->>Svc: Existing Sale Record
            Svc-->>API: Return Cached Sale
            API-->>Owner: 200 OK (Previous Sale)
        end
    end

    Svc->>DB: BEGIN TRANSACTION (ISOLATION LEVEL READ COMMITTED)
    
    Note over Svc,DB: 1. Lock Variant Rows in Deterministic Order (prevent deadlock)
    Svc->>DB: SELECT id, selling_price, current_stock, hpp_last FROM product_variants WHERE id IN (...) ORDER BY id FOR UPDATE
    DB-->>Svc: Locked variants

    loop For each item in cart
        alt current_stock < requested_qty
            Svc->>DB: ROLLBACK
            Svc-->>API: ErrInsufficientStock (409 Conflict)
            API-->>Owner: 409 Conflict: Variant out of stock
        end
    end

    Note over Svc: 2. Calculate Totals & Snapshot COGS
    Note over Svc: item_cogs = qty * variant.hpp_last<br/>item_revenue = qty * variant.selling_price<br/>total_amount = Σ item_revenue<br/>total_cogs = Σ item_cogs

    Note over Svc,DB: 3. Insert Sale Header & Items
    Svc->>DB: INSERT INTO sales_transactions (total_amount, total_cogs, payment_method, note, idempotency_key) VALUES (...) RETURNING id
    Svc->>DB: INSERT INTO sales_items (sale_id, variant_id, quantity, unit_price, unit_cost, subtotal_amount, subtotal_cogs) VALUES (...)

    Note over Svc,DB: 4. Decrement Stock
    loop For each item in cart
        Svc->>DB: UPDATE product_variants SET current_stock = current_stock - $1, updated_at = NOW() WHERE id = $2
    end

    Svc->>DB: COMMIT TRANSACTION
    DB-->>Svc: Transaction Committed
    Svc-->>API: Sale Confirmation
    API-->>Owner: 201 Created (Sale receipt & updated stock)
```

---

## 6. Project Directory Scaffolding Blueprint

```text
dunia-snack-erp/
├── PRD.md
├── AGENTS.md
├── TASK.md
├── DESIGN.md
├── docker-compose.yml
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   │   └── config.go
│   │   ├── domain/
│   │   │   ├── product.go
│   │   │   ├── packaging.go
│   │   │   ├── bulk_lot.go
│   │   │   ├── repacking.go
│   │   │   ├── sales.go
│   │   │   ├── stock_opname.go
│   │   │   └── dashboard.go
│   │   ├── handler/
│   │   │   ├── middleware.go
│   │   │   ├── auth_handler.go
│   │   │   ├── product_handler.go
│   │   │   ├── repacking_handler.go
│   │   │   ├── sales_handler.go
│   │   │   ├── opname_handler.go
│   │   │   └── dashboard_handler.go
│   │   ├── service/
│   │   │   ├── product_service.go
│   │   │   ├── costing_service.go
│   │   │   ├── sales_service.go
│   │   │   ├── opname_service.go
│   │   │   └── report_service.go
│   │   └── repository/
│   │       ├── db.go
│   │       ├── product_repo.go
│   │       ├── bulk_lot_repo.go
│   │       ├── repacking_repo.go
│   │       ├── sales_repo.go
│   │       └── opname_repo.go
│   ├── migrations/
│   │   ├── 000001_create_products_and_recipes.down.sql
│   │   ├── 000001_create_products_and_recipes.up.sql
│   │   ├── 000002_create_raw_bulk_and_repacking.down.sql
│   │   ├── 000002_create_raw_bulk_and_repacking.up.sql
│   │   ├── 000003_create_sales_transactions.down.sql
│   │   ├── 000003_create_sales_transactions.up.sql
│   │   ├── 000004_create_stock_opnames.down.sql
│   │   └── 000004_create_stock_opnames.up.sql
│   ├── go.mod
│   └── go.sum
└── frontend/
    ├── src/
    │   ├── lib/
    │   │   ├── api/
    │   │   │   └── client.js
    │   │   ├── components/
    │   │   │   ├── Header.svelte
    │   │   │   ├── BottomNav.svelte
    │   │   │   └── CartDrawer.svelte
    │   │   ├── stores/
    │   │   │   ├── auth.js
    │   │   │   └── cart.js
    │   │   └── utils/
    │   │       └── currency.js
    │   ├── routes/
    │   │   ├── +page.svelte           # POS View
    │   │   ├── repack/+page.svelte     # Repackaging Wizard
    │   │   ├── audit/+page.svelte      # Stock Opname & Prive
    │   │   ├── dashboard/+page.svelte  # Financial Summary
    │   │   └── catalog/+page.svelte    # Master Data Admin
    │   ├── app.html
    │   └── app.css
    ├── static/
    │   ├── manifest.json
    │   └── icons/
    ├── package.json
    ├── svelte.config.js
    ├── tailwind.config.js
    └── vite.config.js
```
