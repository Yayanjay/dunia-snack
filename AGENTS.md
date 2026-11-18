# Dunia Snack ERP — Agent Guidelines & Architecture

## 1. Project Overview
**Dunia Snack ERP** is an ERP & Point-of-Sale (POS) system for a single-owner snack repackaging and desk/honesty-store retail business.
- **Reference Document:** [PRD.md](file:///Users/zayyanabdillah/project/software/dunia-snack-erp/PRD.md)
- **Primary Platform:** Mobile-first Web / PWA (optimized for fast <5s checkout standing at an office desk).
- **Core Operations:** Bulk procurement (by weight) → Repackaging sessions (BOM + yield/waste tracking + atomic HPP calculation) → Desk & Honesty-store sales → Stock audits & shrinkage tracking.

---

## 2. Core Development Workflow Rules
- **Code Generation & Execution:** Whenever starting coding, always spawn Antigravity to write and execute code.
- **Git Commits:** All git commits must include the trailer:
  `Co-authored-by: OpenBot <335604065+openbotgit[bot]@users.noreply.github.com>`

---

## 3. Technology Stack & Technical Constraints

| Layer | Technology | Rules & Constraints |
|---|---|---|
| **Frontend** | Svelte + Vite + Tailwind CSS | Mobile-first responsive UI, PWA service worker for app-shell caching, fast touch interactions. |
| **Backend** | Go (`net/http` or `chi`) | Single deployable binary, idiomatic Go, clean domain separation (handlers -> domain services -> repositories). |
| **Database** | PostgreSQL | ACID compliance, explicit transaction isolation for stock mutations. |
| **Data Access** | **Raw SQL** (`pgx/v5` or `sqlc`) | **STRICTLY NO ORM**. Parameterized queries only (`$1`, `$2`). Zero dynamic SQL concatenation. |
| **Currency & Numbers** | `NUMERIC(14, 2)` / `shopspring/decimal` | **NEVER use `float64` for monetary values, prices, or HPP calculations.** |
| **Database Migrations** | Plain SQL files (`goose` or `golang-migrate`) | Sequential, reproducible, version-controlled up/down migration files. |

---

## 4. Channel Roles & Responsibilities

1. **System Architect** (`@System Architect`):
   - Scopes client requirements and validates implementation against `PRD.md`.
   - Maintains ERDs, system topologies, and Mermaid sequence flows.
   - Defines API contracts and data schemas.
2. **Backend Architect** (`@Backend Architect`):
   - Implements Go domain services, HTTP handlers, and raw SQL repositories.
   - Manages PostgreSQL schema migrations and atomic database transactions.
   - Enforces business calculation formulas (Weighted Average HPP, FIFO/Lot tracking, stock deductions).
3. **Frontend Developer** (`@Frontend Developer`):
   - Implements Svelte SPA components, state management, and mobile-friendly POS interface.
   - Ensures mobile layout works seamlessly for quick sales logging (<5s per checkout).
   - Manages PWA app-shell and offline-friendly assets.
4. **Security Specialist** (`@Security Specialist`):
   - Audits all raw SQL statements for parameterization and SQL injection vulnerabilities.
   - Reviews input validation, boundary checking, and defensive error handling.
   - Enforces OWASP API security hygiene.

---

## 5. Domain Invariants & Business Logic

- **Atomic Repackaging Sessions:**
  - Bulk raw material lots and packaging materials (BOM) must be decremented in the exact same transaction where new retail variant packs are credited.
  - Repackaging batch calculates unit HPP: `(Bulk Cost Allocated + Packaging BOM Cost) / Output Quantity`.
- **Atomic Sales Checkout:**
  - Sales decrement retail pack stock and log the snapshot HPP at time of sale for accurate COGS (Cost of Goods Sold).
  - V1 is strictly immediate payment (Cash, QRIS, Bank Transfer) — no kasbon / accounts receivable.
- **Stock Integrity & Shrinkage:**
  - Physical stock counts (audits) reconcile variances directly into shrinkage loss accounts.
  - Owner consumption (prive) and tasting must be recorded at unit HPP as expense/loss, never mixed with unrecorded inventory.
- **No Negative Stock:**
  - Inventory checks must guard against negative inventory balances unless an explicit audit correction is logged.

---

## 6. Repository Layout (Target Structure)

```text
dunia-snack-erp/
├── PRD.md                  # Complete product requirements document
├── AGENTS.md               # Architecture and agent development instructions
├── backend/                # Go API server
│   ├── cmd/api/            # Application entry point
│   ├── internal/
│   │   ├── domain/         # Business entities & interfaces
│   │   ├── service/        # Business logic & HPP formulas
│   │   ├── repository/     # Raw SQL queries & pgx database access
│   │   └── handler/        # HTTP REST handlers
│   ├── migrations/         # Plain SQL migration files (.sql)
│   ├── go.mod
│   └── go.sum
└── frontend/               # Svelte PWA client
    ├── src/
    │   ├── lib/            # Components, stores, and API clients
    │   └── routes/         # Application pages (POS, Repack, Audit, Dashboard)
    ├── package.json
    ├── svelte.config.js
    └── vite.config.js
```
