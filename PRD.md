# PRD — Dunia Snack ERP

**Version:** 1.0
**Status:** Draft
**Owner:** Zayyan (single business owner)
**Last updated:** 16 November 2026

---

## 1. Overview

### 1.1 Background

A small side business selling repackaged snacks at an office desk. Stock is bought in bulk (several kilograms), repacked into smaller retail packs, and sold to coworkers. Sales happen in two modes: direct desk sales when the owner is present, and a self-serve "honesty store" mode when the owner is away (coworkers take a pack and pay via cash box or static QRIS).

The business currently has **3 snack types × 2 package variants = 6 SKUs**, but the data model must support growth (more snacks, more variants, more packaging materials).

### 1.2 Problem Statement

| Problem | Impact |
|---|---|
| No record of bulk purchases vs. repackaged output | Unknown yield, unknown true cost per pack |
| Packaging materials (pouches, stickers) not costed | HPP and profit are overstated |
| Repacking waste (crumbs, dropped pieces) untracked | Stock count drifts from reality |
| Owner snacking mixed with retail stock | Inventory mismatch, unclear personal vs. business consumption |
| Sales logged only in memory / chat | No revenue, margin, or best-seller insight |
| No periodic stock count | Unpaid / missing packs are invisible |

### 1.3 Goals

1. One place to record bulk purchase → repackaging → sale → profit, with accurate per-unit HPP.
2. Accurate desk stock at all times, including waste, owner consumption, and audit shrinkage.
3. Fast (< 5 seconds) mobile sales logging, usable while standing at the desk.
4. Clear daily/monthly view of revenue, net profit, and loss breakdown.

### 1.4 Non-Goals (v1)

- Multi-user / multi-tenant, employee accounts, or role-based access control.
- Kasbon / pay-later ledger (explicitly **out of scope** — all sales are paid immediately).
- Customer loyalty, vouchers, or discount engine.
- Native iOS/Android app (PWA is sufficient).
- Accounting-grade general ledger, tax reporting, or e-invoicing.

### 1.5 Confirmed Decisions (from discovery interview)

| Topic | Decision |
|---|---|
| Sales model | Hybrid: direct desk sales + honesty store |
| App users | Owner only (no buyer-facing app, no login for coworkers) |
| Payment methods | Cash, static QRIS, direct bank/e-wallet transfer |
| Kasbon / pay later | Not supported |
| Catalog size | 3 snacks × 2 variants (6 SKUs), model must scale |
| Procurement | Buy bulk by weight, repack into retail packs |
| Packaging cost | Included in HPP (pouches, stickers, etc.) |
| Loss tracking | Owner consumption, repacking waste, audit shrinkage |
| Primary device | Mobile web / PWA |
| Stack | Svelte + Go + PostgreSQL, raw SQL (no ORM) |

---

## 2. Users & Personas

| Actor | Description | Interaction |
|---|---|---|
| **Owner (primary actor)** | Runs the business, buys stock, repacks, sells, audits. The only app user. | Full access via mobile PWA |
| **Coworker / Buyer (secondary actor)** | Buys snacks at the desk or via honesty-store mode. Does **not** log into the app. | Physical interaction only; owner records the sale |
| **Payment Provider (external actor)** | Static QRIS (GoPay/OVO/Dana/ShopeePay) and bank transfer. | External; app only records the selected method, no API integration in v1 |

---

## 3. Business Flow

```mermaid
flowchart LR
    A["Bulk purchase<br/>(kg / grams)"] --> B["Repackaging session"]
    P["Packaging materials<br/>(pouch, sticker, silica)"] --> B
    B --> C["Retail packs in stock<br/>(6 SKUs)"]
    B --> W["Waste / crumbs<br/>(recorded grams)"]
    B --> O1["Owner tasting<br/>(recorded grams)"]
    C --> S["Sale<br/>(Cash / QRIS / Transfer)"]
    C --> AU["Stock audit<br/>(physical count)"]
    C --> O2["Owner consumption<br/>(recorded at HPP)"]
    S --> R["Revenue"]
    AU --> L["Shrinkage / loss"]
    W --> L
    O1 --> L
    O2 --> L
    R --> F["Profit report"]
    L --> F
```

### 3.1 Sales modes

| Mode | Trigger | App behaviour |
|---|---|---|
| **Direct sale** | Owner at desk, buyer pays | Owner taps variant + qty, picks payment method, confirms |
| **Honesty store** | Owner away (meeting/lunch) | Buyer takes pack and pays (cash box / static QRIS). Owner reconciles later via a bulk "honesty sale" entry and/or the next stock audit |

Because there is no kasbon and no buyer login, the app records **payments received**, not receivables.

---

## 4. Use Cases

### 4.1 Use Case Diagram

```mermaid
flowchart LR
    Owner(["Owner"])
    Buyer(["Coworker / Buyer"])
    Pay(["Payment Provider<br/>(QRIS / Bank)"])

    subgraph SYS["Dunia Snack ERP (PWA)"]
        UC01(["Manage snacks & variants"])
        UC02(["Manage packaging materials"])
        UC03(["Record bulk purchase"])
        UC04(["Run repackaging batch<br/>(compute HPP)"])
        UC05(["Record sale<br/>(cash / QRIS / transfer)"])
        UC06(["Record owner consumption"])
        UC07(["Run stock audit / opname"])
        UC08(["View dashboard & profit"])
        UC09(["View best sellers"])
        UC10(["View low-stock alerts"])
        UC11(["Record honesty-store sales"])
    end

    Owner --> UC01
    Owner --> UC02
    Owner --> UC03
    Owner --> UC04
    Owner --> UC05
    Owner --> UC06
    Owner --> UC07
    Owner --> UC08
    Owner --> UC09
    Owner --> UC10
    Owner --> UC11

    Buyer -. "takes pack, pays" .-> Pay
    Pay -. "manual confirmation" .-> Owner
    UC05 -. "includes" .-> UC11
    UC07 -. "reconciles" .-> UC11
```

### 4.2 Use case summary

| ID | Use case | Actor | Priority |
|---|---|---|---|
| UC-01 | Manage snacks & packaging variants | Owner | Must |
| UC-02 | Manage packaging materials | Owner | Must |
| UC-03 | Record bulk purchase | Owner | Must |
| UC-04 | Run repackaging batch + HPP | Owner | Must |
| UC-05 | Record sale | Owner | Must |
| UC-06 | Record owner consumption (prive) | Owner | Must |
| UC-07 | Stock audit / stock opname | Owner | Must |
| UC-08 | Dashboard: revenue, profit, losses | Owner | Must |
| UC-09 | Best-selling variants | Owner | Should |
| UC-10 | Low-stock alerts | Owner | Should |
| UC-11 | Honesty-store bulk sale entry | Owner | Should |

---

## 5. Functional Requirements

### 5.1 Master data

- **FR-01** Create/edit/deactivate snacks (name, category, notes).
- **FR-02** Create/edit/deactivate package variants per snack: label (e.g. `Small 50g`), target weight (grams), selling price (IDR), low-stock threshold.
- **FR-03** Every variant has a **packaging recipe (BOM)**: list of packaging materials + quantity per pack.
- **FR-04** Packaging materials have a unit cost and a stock quantity (pouches, stickers, silica gel).
- **FR-05** Soft-delete only: historical sales/repackaging rows must remain valid. Deactivated items are hidden from the POS grid.

### 5.2 Procurement & repackaging

- **FR-06** Record a bulk purchase: snack, date, gross weight (grams), total cost (incl. transport), vendor note. System computes `cost_per_gram`.
- **FR-07** Bulk purchases track `remaining_weight_grams`; repackaging consumes from a selected purchase lot (manual selection, FIFO suggested).
- **FR-08** Repackaging session input: bulk lot, weight used (grams), waste weight (grams), owner tasting (grams), output units per variant.
- **FR-09** On submit, the system **atomically**:
  1. validates available bulk weight and packaging material stock,
  2. computes HPP per produced unit,
  3. inserts the batch + output rows,
  4. decrements bulk `remaining_weight_grams`,
  5. decrements packaging material stock,
  6. increments variant `current_stock`.
- **FR-10** HPP per unit (see §6.2) is snapshotted onto the produced units for later profit calculation.

### 5.3 Sales

- **FR-11** Mobile POS grid of active variants with stock badge and price.
- **FR-12** Cart supports qty +/-; single checkout with one payment method per sale.
- **FR-13** Payment methods: `CASH`, `QRIS`, `TRANSFER`.
- **FR-14** Sale submission is atomic: validate stock `FOR UPDATE`, insert sale + items with **unit_cost snapshot**, decrement stock.
- **FR-15** Insufficient stock blocks the sale with a clear message.
- **FR-16** Optional note field (e.g. "honesty box", buyer initials) — free text only, no buyer accounts.
- **FR-17** Sale can be voided same-day (creates reversal adjustment + restores stock), audit-logged.

### 5.4 Inventory adjustments & audits

- **FR-18** Quick action: **owner consumption** — pick variant + qty, recorded at HPP, decrements stock.
- **FR-19** Quick action: **waste/damage** — pick variant + qty, recorded at HPP.
- **FR-20** Stock audit: for each variant, enter physical count. System computes `delta = expected - counted`.
  - `delta > 0` → shrinkage (missing), recorded at HPP.
  - `delta < 0` → surplus, recorded as positive adjustment with a required note.
- **FR-21** Audit submission updates `current_stock` to the counted value and writes one adjustment row per non-zero delta.
- **FR-22** Every stock-moving event is traceable: sale, repackaging output, consumption, waste, audit delta.

### 5.5 Reporting & dashboard

- **FR-23** Dashboard period selector: today / this week / this month / custom range.
- **FR-24** Metrics: revenue, COGS, gross profit, total loss (waste + shrinkage + owner consumption), net profit.
- **FR-25** Loss breakdown by category, with rupiah value and % of revenue.
- **FR-26** Best sellers: top variants by units and by gross profit contribution.
- **FR-27** Low-stock list using each variant's `min_stock_alert`.
- **FR-28** Payment method split (cash vs QRIS vs transfer).
- **FR-29** Stock valuation at HPP for current desk inventory.

---

## 6. Business Rules & Calculations

### 6.1 Terminology

| Term | Meaning |
|---|---|
| Bulk lot | A purchase of raw snack by weight |
| Retail unit | One finished pack of a variant |
| HPP | Harga Pokok Penjualan — cost per finished pack |
| Prive | Owner's personal withdrawal/consumption of business stock |
| Shrinkage | Stock missing without explanation (audit delta) |

### 6.2 HPP formula

```
cost_per_gram    = bulk_total_cost / bulk_gross_weight
snack_cost       = produced_net_weight × cost_per_gram
packaging_cost   = Σ(material.unit_cost × recipe.qty)   per pack
waste_cost       = waste_weight × cost_per_gram
total_batch_cost = snack_cost + packaging_cost + waste_cost
HPP_unit         = total_batch_cost / units_produced
```

Rules:

- `produced_net_weight = weight_used − waste_weight − owner_tasting_weight`
- Packaging cost is charged only to packs actually produced.
- Waste cost is absorbed by the produced units (it inflates HPP), so profit reflects reality.
- Owner tasting during repacking is recorded as `OWNER_CONSUMPTION` at `cost_per_gram`, **not** as waste, so the personal habit is visible separately.
- Money uses `NUMERIC(14,2)`; `cost_per_gram` uses `NUMERIC(14,6)` to avoid rounding loss. No floats anywhere.

### 6.3 Profit formulas

```
revenue         = Σ sale_items.quantity × unit_price
cogs            = Σ sale_items.quantity × unit_cost        -- snapshot at sale time
gross_profit    = revenue − cogs
total_loss      = waste + shrinkage + owner_consumption     -- all valued at HPP
net_profit      = gross_profit − total_loss
inventory_value = Σ variant.current_stock × variant.hpp_last
```

### 6.4 Validation rules

- Selling price must be > 0 and should warn if `< HPP` (negative margin).
- Weight used ≤ bulk lot remaining weight.
- Units produced ≥ 1; waste and tasting weights cannot be negative.
- Packaging material stock must cover the recipe for the batch.
- Stock cannot go negative; the only exception is an audit surplus entry.

---

## 7. Data Model

### 7.1 Entity-Relationship Diagram (ERD)

```mermaid
erDiagram
    SNACKS ||--o{ PRODUCT_VARIANTS : "has variants"
    SNACKS ||--o{ BULK_PURCHASES : "bought as"
    PACKAGING_MATERIALS ||--o{ VARIANT_PACKAGING_RECIPES : "used in"
    PRODUCT_VARIANTS ||--o{ VARIANT_PACKAGING_RECIPES : "requires"
    BULK_PURCHASES ||--o{ REPACKAGING_BATCHES : "consumed by"
    REPACKAGING_BATCHES ||--o{ REPACKAGING_ITEMS : "produces"
    PRODUCT_VARIANTS ||--o{ REPACKAGING_ITEMS : "produced as"
    SALES ||--|{ SALE_ITEMS : "contains"
    PRODUCT_VARIANTS ||--o{ SALE_ITEMS : "sold as"
    PRODUCT_VARIANTS ||--o{ INVENTORY_ADJUSTMENTS : "adjusted by"

    SNACKS {
        serial id PK
        varchar name
        varchar category
        boolean is_active
        timestamptz created_at
    }

    PRODUCT_VARIANTS {
        serial id PK
        int snack_id FK
        varchar name
        numeric target_weight_grams
        numeric selling_price
        numeric hpp_last
        int current_stock
        int min_stock_alert
        boolean is_active
    }

    PACKAGING_MATERIALS {
        serial id PK
        varchar name
        numeric unit_cost
        int current_stock
    }

    VARIANT_PACKAGING_RECIPES {
        int variant_id PK, FK
        int material_id PK, FK
        int quantity
    }

    BULK_PURCHASES {
        serial id PK
        int snack_id FK
        date purchase_date
        numeric gross_weight_grams
        numeric remaining_weight_grams
        numeric total_cost
        numeric cost_per_gram
        text vendor_notes
    }

    REPACKAGING_BATCHES {
        serial id PK
        int bulk_purchase_id FK
        timestamptz batch_at
        numeric input_weight_grams
        numeric waste_weight_grams
        numeric owner_tasting_weight_grams
        text notes
    }

    REPACKAGING_ITEMS {
        serial id PK
        int batch_id FK
        int variant_id FK
        int units_produced
        numeric unit_cost
    }

    SALES {
        serial id PK
        timestamptz sold_at
        varchar payment_method
        numeric total_amount
        text notes
        boolean is_void
    }

    SALE_ITEMS {
        serial id PK
        int sale_id FK
        int variant_id FK
        int quantity
        numeric unit_price
        numeric unit_cost
    }

    INVENTORY_ADJUSTMENTS {
        serial id PK
        int variant_id FK
        varchar adjustment_type
        int quantity_change
        numeric cost_value
        text reason
        timestamptz created_at
    }
```

Relationship notes:

- `VARIANT_PACKAGING_RECIPES` is the BOM that makes HPP include pouch + sticker cost.
- `SALE_ITEMS.unit_cost` is a **snapshot** so old sales keep their historical HPP.
- `REPACKAGING_ITEMS.unit_cost` snapshots HPP at production time.
- `INVENTORY_ADJUSTMENTS` is the single ledger for prive, waste, audit shrink/surplus, and voids.

### 7.2 Enum values

| Column | Values |
|---|---|
| `sales.payment_method` | `CASH`, `QRIS`, `TRANSFER` |
| `inventory_adjustments.adjustment_type` | `OWNER_CONSUMPTION`, `WASTE`, `SHRINKAGE_AUDIT`, `SURPLUS_AUDIT`, `SALE_VOID` |

### 7.3 DDL reference

```sql
CREATE TABLE snacks (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    category    VARCHAR(50),
    description TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE product_variants (
    id                  SERIAL PRIMARY KEY,
    snack_id            INT NOT NULL REFERENCES snacks(id),
    name                VARCHAR(50) NOT NULL,
    target_weight_grams NUMERIC(10,2) NOT NULL CHECK (target_weight_grams > 0),
    selling_price       NUMERIC(14,2) NOT NULL CHECK (selling_price > 0),
    hpp_last            NUMERIC(14,2) NOT NULL DEFAULT 0,
    current_stock       INT NOT NULL DEFAULT 0 CHECK (current_stock >= 0),
    min_stock_alert     INT NOT NULL DEFAULT 5,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (snack_id, name)
);

CREATE TABLE packaging_materials (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(100) NOT NULL,
    unit_cost     NUMERIC(14,2) NOT NULL CHECK (unit_cost >= 0),
    current_stock INT NOT NULL DEFAULT 0 CHECK (current_stock >= 0),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE variant_packaging_recipes (
    variant_id  INT NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    material_id INT NOT NULL REFERENCES packaging_materials(id) ON DELETE CASCADE,
    quantity    INT NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (variant_id, material_id)
);

CREATE TABLE bulk_purchases (
    id                     SERIAL PRIMARY KEY,
    snack_id               INT NOT NULL REFERENCES snacks(id),
    purchase_date          DATE NOT NULL DEFAULT CURRENT_DATE,
    gross_weight_grams     NUMERIC(12,2) NOT NULL CHECK (gross_weight_grams > 0),
    remaining_weight_grams NUMERIC(12,2) NOT NULL CHECK (remaining_weight_grams >= 0),
    total_cost             NUMERIC(14,2) NOT NULL CHECK (total_cost >= 0),
    cost_per_gram          NUMERIC(14,6) NOT NULL CHECK (cost_per_gram > 0),
    vendor_notes           TEXT,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE repackaging_batches (
    id                         SERIAL PRIMARY KEY,
    bulk_purchase_id           INT NOT NULL REFERENCES bulk_purchases(id),
    batch_at                   TIMESTAMPTZ NOT NULL DEFAULT now(),
    input_weight_grams         NUMERIC(12,2) NOT NULL CHECK (input_weight_grams > 0),
    waste_weight_grams         NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (waste_weight_grams >= 0),
    owner_tasting_weight_grams NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (owner_tasting_weight_grams >= 0),
    notes                      TEXT
);

CREATE TABLE repackaging_items (
    id             SERIAL PRIMARY KEY,
    batch_id       INT NOT NULL REFERENCES repackaging_batches(id) ON DELETE CASCADE,
    variant_id     INT NOT NULL REFERENCES product_variants(id),
    units_produced INT NOT NULL CHECK (units_produced > 0),
    unit_cost      NUMERIC(14,2) NOT NULL CHECK (unit_cost >= 0)
);

CREATE TABLE sales (
    id             SERIAL PRIMARY KEY,
    sold_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    payment_method VARCHAR(10) NOT NULL
                   CHECK (payment_method IN ('CASH','QRIS','TRANSFER')),
    total_amount   NUMERIC(14,2) NOT NULL CHECK (total_amount >= 0),
    notes          TEXT,
    is_void        BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE sale_items (
    id         SERIAL PRIMARY KEY,
    sale_id    INT NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    variant_id INT NOT NULL REFERENCES product_variants(id),
    quantity   INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(14,2) NOT NULL,
    unit_cost  NUMERIC(14,2) NOT NULL
);

CREATE TABLE inventory_adjustments (
    id              SERIAL PRIMARY KEY,
    variant_id      INT NOT NULL REFERENCES product_variants(id),
    adjustment_type VARCHAR(25) NOT NULL
                    CHECK (adjustment_type IN
                      ('OWNER_CONSUMPTION','WASTE','SHRINKAGE_AUDIT',
                       'SURPLUS_AUDIT','SALE_VOID')),
    quantity_change INT NOT NULL,
    cost_value      NUMERIC(14,2) NOT NULL DEFAULT 0,
    reason          TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_sales_sold_at ON sales (sold_at);
CREATE INDEX idx_sale_items_variant ON sale_items (variant_id);
CREATE INDEX idx_adjustments_created_at ON inventory_adjustments (created_at);
CREATE INDEX idx_bulk_remaining ON bulk_purchases (snack_id, remaining_weight_grams);
```

---

## 8. System Architecture

```mermaid
flowchart TB
    subgraph Client["Mobile Browser / PWA"]
        S["Svelte SPA<br/>POS · Repack · Audit · Dashboard"]
        SW["Service Worker<br/>(app shell cache)"]
    end

    subgraph Server["Go API (single binary)"]
        H["HTTP handlers<br/>net/http or chi"]
        SVC["Domain services<br/>pricing · stock · reporting"]
        REPO["Repositories<br/>raw SQL"]
    end

    DB[("PostgreSQL")]

    S -->|"JSON / REST"| H
    SW -.-> S
    H --> SVC --> REPO --> DB
```

### 8.1 Stack decisions

| Layer | Choice | Notes |
|---|---|---|
| Frontend | Svelte + Vite + Tailwind CSS | PWA, mobile-first |
| Backend | Go (net/http or chi) | Single deployable binary |
| Database | PostgreSQL | Transactions for stock integrity |
| Data access | **Raw SQL** with `pgx/v5` (optionally `sqlc` codegen — not an ORM) | Explicit queries, no hidden magic |
| Money | `NUMERIC` + `shopspring/decimal` in Go | Never `float64` for money |
| Migrations | Plain SQL files (`golang-migrate` or `goose`) | Ordered, versioned |

### 8.2 API surface (v1)

| Method | Path | Purpose |
|---|---|---|
| GET/POST | `/api/snacks` | List / create snacks |
| PATCH/DELETE | `/api/snacks/{id}` | Update / deactivate |
| GET/POST | `/api/variants` | List / create variants |
| PATCH | `/api/variants/{id}` | Update variant + recipe |
| GET/POST | `/api/packaging-materials` | Packaging catalog |
| POST | `/api/bulk-purchases` | Record bulk purchase |
| GET | `/api/bulk-purchases` | List lots + remaining weight |
| POST | `/api/repackaging` | Execute repackaging batch (atomic) |
| GET | `/api/repackaging` | Batch history |
| POST | `/api/sales` | Checkout (atomic) |
| POST | `/api/sales/{id}/void` | Same-day void |
| POST | `/api/audits` | Submit stock audit, write adjustments |
| POST | `/api/adjustments` | Owner consumption / waste |
| GET | `/api/dashboard/summary?from=&to=` | Revenue, profit, loss breakdown |
| GET | `/api/reports/best-sellers?from=&to=` | Best sellers |
| GET | `/api/alerts/low-stock` | Low stock list |

---

## 9. Sequence Diagrams

### 9.1 Record a sale (checkout)

```mermaid
sequenceDiagram
    autonumber
    actor O as Owner
    participant UI as Svelte PWA
    participant API as Go API
    participant DB as PostgreSQL

    O->>UI: Tap variant + qty (cart)
    O->>UI: Choose payment method, tap Confirm
    UI->>API: POST /api/sales {items, payment_method, idempotency_key}
    API->>API: Validate payload (qty > 0, method enum)
    API->>DB: BEGIN
    API->>DB: SELECT id, current_stock, selling_price<br/>FROM product_variants<br/>WHERE id = ANY($1) FOR UPDATE
    alt stock insufficient
        API->>DB: ROLLBACK
        API-->>UI: 409 OUT_OF_STOCK {variant, available}
        UI-->>O: Highlight item, block checkout
    else stock available
        API->>DB: INSERT INTO sales (...) RETURNING id
        API->>DB: INSERT INTO sale_items<br/>(unit_price, unit_cost snapshot)
        API->>DB: UPDATE product_variants<br/>SET current_stock = current_stock - qty
        API->>DB: COMMIT
        API-->>UI: 201 {sale_id, total_amount}
        UI-->>O: Success toast + refreshed stock badge
    end
```

### 9.2 Repackaging batch (HPP calculation)

```mermaid
sequenceDiagram
    autonumber
    actor O as Owner
    participant UI as Svelte PWA
    participant API as Go API
    participant DB as PostgreSQL

    O->>UI: Open repack screen, pick bulk lot
    UI->>API: GET /api/bulk-purchases?snack_id=
    API->>DB: SELECT lots with remaining_weight_grams > 0
    API-->>UI: Lot list + cost_per_gram
    O->>UI: Enter weight used, waste, tasting, output units
    UI->>API: POST /api/repackaging {bulk_id, weights, items[]}
    API->>DB: BEGIN
    API->>DB: SELECT remaining_weight_grams, cost_per_gram<br/>FROM bulk_purchases WHERE id=$1 FOR UPDATE
    API->>DB: SELECT recipe + packaging stock
    alt insufficient bulk weight or packaging
        API->>DB: ROLLBACK
        API-->>UI: 422 INVALID_BATCH {reason}
        UI-->>O: Show which input is short
    else valid
        API->>API: snack_cost = net_weight × cost_per_gram<br/>packaging_cost = Σ(recipe × unit_cost)<br/>waste_cost = waste × cost_per_gram<br/>HPP_unit = total_batch_cost / units
        API->>DB: INSERT repackaging_batches
        API->>DB: INSERT repackaging_items (unit_cost = HPP)
        API->>DB: UPDATE bulk_purchases SET remaining_weight_grams -=
        API->>DB: UPDATE packaging_materials SET current_stock -=
        API->>DB: INSERT inventory_adjustments (OWNER_CONSUMPTION for tasting)
        API->>DB: UPDATE product_variants<br/>SET current_stock += units, hpp_last = HPP
        API->>DB: COMMIT
        API-->>UI: 201 {batch_id, hpp_per_variant}
        UI-->>O: Show HPP vs selling price + margin
    end
```

### 9.3 Owner consumption (quick log)

```mermaid
sequenceDiagram
    autonumber
    actor O as Owner
    participant UI as Svelte PWA
    participant API as Go API
    participant DB as PostgreSQL

    O->>UI: Tap "I ate this" on a variant
    UI->>API: POST /api/adjustments<br/>{variant_id, qty, type: OWNER_CONSUMPTION}
    API->>DB: BEGIN
    API->>DB: SELECT current_stock, hpp_last FOR UPDATE
    alt stock < qty
        API->>DB: ROLLBACK
        API-->>UI: 409 INSUFFICIENT_STOCK
    else ok
        API->>DB: UPDATE product_variants SET current_stock -= qty
        API->>DB: INSERT inventory_adjustments<br/>(quantity_change = -qty, cost_value = qty × hpp_last)
        API->>DB: COMMIT
        API-->>UI: 201
        UI-->>O: Logged as prive (not shrinkage)
    end
```

### 9.4 Stock audit / stock opname

```mermaid
sequenceDiagram
    autonumber
    actor O as Owner
    participant UI as Svelte PWA
    participant API as Go API
    participant DB as PostgreSQL

    O->>UI: Open audit screen
    UI->>API: GET /api/variants (expected stock)
    API-->>UI: Variants + current_stock
    O->>UI: Enter physical count per variant
    UI->>API: POST /api/audits {counts[]}
    API->>DB: BEGIN
    loop each variant
        API->>DB: SELECT current_stock, hpp_last FOR UPDATE
        API->>API: delta = expected - counted
        alt delta > 0 (missing)
            API->>DB: INSERT inventory_adjustments<br/>(SHRINKAGE_AUDIT, -delta, delta × hpp)
        else delta < 0 (surplus)
            API->>DB: INSERT inventory_adjustments<br/>(SURPLUS_AUDIT, |delta|, reason required)
        end
        API->>DB: UPDATE product_variants SET current_stock = counted
    end
    API->>DB: COMMIT
    API-->>UI: 200 {total_shrinkage_value}
    UI-->>O: Audit summary + loss impact on profit
```

### 9.5 Dashboard summary query

```mermaid
sequenceDiagram
    autonumber
    actor O as Owner
    participant UI as Svelte PWA
    participant API as Go API
    participant DB as PostgreSQL

    O->>UI: Open dashboard (this month)
    UI->>API: GET /api/dashboard/summary?from=&to=
    API->>DB: SELECT revenue, COGS from sales + sale_items
    API->>DB: SELECT loss grouped by adjustment_type
    API->>DB: SELECT inventory value (stock × hpp_last)
    API->>DB: SELECT low-stock variants
    API->>API: gross_profit = revenue - cogs<br/>net_profit = gross_profit - total_loss
    API-->>UI: Summary JSON
    UI-->>O: KPI cards + loss breakdown + alerts
```

---

## 10. Non-Functional Requirements

| ID | Requirement |
|---|---|
| NFR-01 | POS checkout response < 300 ms on office Wi-Fi; UI feedback < 100 ms |
| NFR-02 | PWA installable; app shell cached so the POS screen opens offline (writes require connection in v1) |
| NFR-03 | Mobile-first layout, 360 px width minimum, 44 px touch targets |
| NFR-04 | All stock mutations inside DB transactions with row locks (`SELECT ... FOR UPDATE`) |
| NFR-05 | Money stored as `NUMERIC`, never floats; rounding to 2 decimals only at display |
| NFR-06 | Single-owner auth: one account, password/session cookie or bearer token; HTTPS only |
| NFR-07 | Daily `pg_dump` backup to local disk/cloud; restore documented |
| NFR-08 | Idempotency key on `POST /api/sales` to prevent double-submit on flaky mobile network |
| NFR-09 | Audit trail: `inventory_adjustments` + `created_at` on all transactional tables |

---

## 11. Validation Scenarios (Acceptance Criteria)

| Scenario | Expected |
|---|---|
| Repack 1 kg into 20 small packs, waste 40 g, tasting 20 g, pouch Rp 350 + sticker Rp 150 | HPP = (940 g × cost/g + 20 × 500) / 20, stock +20, packaging −20, tasting logged |
| Sell 2 packs cash | Revenue +2 × price, COGS +2 × unit_cost, stock −2 |
| Sale when stock = 0 | 409 error, no rows written |
| Owner eats 1 pack | Stock −1, adjustment `OWNER_CONSUMPTION`, loss increases, revenue unchanged |
| Audit expects 10, counts 8 | Shrinkage 2 packs at HPP, stock set to 8 |
| Audit counts 11 vs expected 10 | Surplus +1 with required note |
| Double-tap Confirm on slow network | Only one sale created (idempotency key) |
| Selling price below HPP | Warning shown before saving variant |

---

## 12. Roadmap

| Phase | Scope |
|---|---|
| **Phase 1 — Foundation** | Postgres schema + migrations, Go project skeleton, master data CRUD (snacks, variants, packaging, recipes) |
| **Phase 2 — Costing engine** | Bulk purchase, repackaging transaction + HPP calculation, packaging stock decrement, owner tasting adjustment |
| **Phase 3 — Selling** | POS grid, checkout transaction, void, payment method tracking, low-stock alerts |
| **Phase 4 — Control** | Stock audit + adjustments, owner consumption quick action |
| **Phase 5 — Insight** | Dashboard metrics, loss breakdown, best sellers, stock valuation |
| **Phase 6 — Polish** | PWA install + offline shell, backups, seed data for the 3 snacks × 2 variants |

---

## 13. Risks & Open Questions

| Risk / Question | Mitigation / Decision needed |
|---|---|
| Honesty-store sales are recorded after the fact → timing mismatch | Use a bulk "honesty sale" entry + weekly audit; acceptable for v1 |
| Packaging material prices change | Store `unit_cost` on the material; HPP snapshot at batch time protects history |
| Bulk purchase transport cost | Included in `total_cost` so `cost_per_gram` is fully loaded |
| Rounding drift on grams | Allow `NUMERIC(12,2)` grams; reconcile residue in the next audit |
| Login simplicity vs security | Single account, long-lived session cookie, HTTPS; no password reset flow in v1 |
| Do we need supplier records? | Not in v1 — vendor is a free-text note |

---

## 14. Appendix — Business Advice: Owner Snacking

**Question:** Should I keep taking snacks from the batch for personal snacking, or "buy them back"?

**Recommendation:** Keep taking them, but **record them as owner consumption (prive) at HPP**, not as waste and not as retail sales.

| Approach | Effect on reports | Verdict |
|---|---|---|
| Ignore it | Stock drifts; looks like theft | No |
| Log as shrinkage/waste | Inflates "loss", hides the real cause | No |
| Log as a normal retail sale to yourself | Fake revenue, fake profit, cash drawer mismatch | No |
| Log as `OWNER_CONSUMPTION` at HPP | Stock accurate, personal habit visible, profit margin honest | Yes |

Rule of thumb: snacks eaten while repacking → record at the **tasting weight** in the batch; snacks taken from finished stock → record via the **"I ate this"** quick action. Both land in the same loss category so the dashboard shows the true cost of the habit, separate from crumbs and missing packs.
