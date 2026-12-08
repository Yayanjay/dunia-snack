# Dunia Snack ERP v2.1

Sistem POS meja kantor, kalkulasi HPP repacking, dan kontrol stok berbasis **Go + SQLite + Svelte 5 (Monochrome Studio PWA)**.

## Fitur Utama
- **Hybrid Mobile vs Desktop:**
  - **HP (`< 900px`):** Fokus transaksi customer (`Kasir` dengan standing-pouch grid, `Stok Meja`, `Ringkasan`, `Riwayat`, dan tombol 2-tap `Ngemil / Rusak`) tanpa menu backoffice.
  - **Laptop / Desktop (`>= 900px`):** Expandable sidebar penuh termasuk **Kulakan Multi-Pack** (`3 × 1kg`, `5 × 1kg` + ongkir -> `Rp/g`), **Studio Repack 1 Layar** (live preview HPP & cek BOM kemasan), **Katalog & Resep BOM Inline**, **Tutup Meja Kejujuran**, dan **Laporan Waterfall Laba Rugi**.
- **SQLite Single-File ACID:** Menggunakan `modernc.org/sqlite` (WAL mode, `BEGIN IMMEDIATE`, raw parameterized SQL tanpa ORM) dan kalkulasi uang berbasis `shopspring/decimal` (tanpa `float64`).

## Menjalankan Secara Lokal

### 1. Backend API (Go + SQLite)
```bash
cd backend
APP_PIN=123456 go run ./cmd/api/main.go
```
Database otomatis dibuat di `./backend/data/dunia_snack.db` lengkap dengan 13 tabel dan katalog awal (3 snack × 2 varian + 4 bahan kemasan).

### 2. Frontend Dev Server (Svelte 5 + Vite)
```bash
cd frontend
pnpm install
pnpm dev
```
Buka `http://localhost:5173` dan login memakai PIN default `123456` (Vite otomatis mem-proxy `/api` ke `:8081`).

## Menjalankan Tes & Build Produksi
```bash
# Backend unit & end-to-end SQLite integration tests
cd backend && go test -v ./...

# Frontend production bundle
cd frontend && pnpm build
```

## Deploy Produksi (Docker Compose + SQLite)
```bash
cp .env.production.example .env
# Isi APP_PIN, APP_SECRET, dan DOMAIN
docker compose -f docker-compose.prod.yml up -d --build
```
Backup konsisten dapat dijalankan dengan:
```bash
./deploy/scripts/backup-db.sh
```
