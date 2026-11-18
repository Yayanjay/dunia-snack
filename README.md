# 🍿 Dunia Snack ERP

Sistem ERP & Point of Sale (POS) modern, aman, dan presisi untuk bisnis repacking snack curah/bal-balan ke kemasan retail (*standing pouch*). Dilengkapi pelacakan HPP dinamis (*Cost of Goods Sold*), formula penyerapan remah (*waste absorption*), manajemen *Bill of Materials* (BOM) kemasan, kasir toko kilat, dan audit stok fisik (*stock opname*).

---

## 🚀 Fitur Utama

- **📦 Sesi Repacking Dinamis**: Konversi karung bal-balan mentah ke kemasan retail (Small 50g, Regular 100g) dengan penyerapan otomatis remah/hancur (*zero-loss costing*).
- **🛒 Point of Sale (POS) Kasir**: Kasir responsif mobile & desktop, kalkulasi kembalian otomatis, struk digital, dan penguncian HPP *real-time*.
- **📊 Dashboard & Analitik Laba**: Metrik omset harian/bulanan, laba kotor, laba bersih riil setelah prive/susut, dan *top-selling items*.
- **🏷️ Manajemen Katalog & BOM**: Kelola master produk snack, varian SKU pack, dan bahan kemasan (standing pouch, label stiker, sarung tangan).
- **📋 Inventaris & Opname**: Audit stok fisik periodik, kalkulasi selisih susut/surplus, dan pencatatan konsumsi owner (*prive ngemil*).
- **🔒 Keamanan Kelas Produksi**: Proteksi 6-digit Store PIN, token sesi berbasis HMAC-SHA256, anti-brute force delay, input sanitization, dan *single source of truth* PostgreSQL.

---

## 🛠️ Tech Stack

- **Backend**: Golang (Go 1.23 / 1.24), `chi/v5` router, `pgx/v5` pool (Raw SQL, No ORM).
- **Frontend**: Svelte 5 + Vite, Tailwind CSS, Plus Jakarta Sans, Google Material Symbols.
- **Database**: PostgreSQL 16 Alpine.
- **Testing**: Python 3 Automated E2E & Security Audit Test Suite, Go standard test runner.

---

## ⚡ Panduan Menjalankan Lokal

### 1. Prasyarat
- Docker & Docker Compose
- Go 1.23+
- Node.js 20+ & pnpm

### 2. Database (PostgreSQL)
```bash
docker compose up -d postgres
```

### 3. Backend API
```bash
cd backend
cp .env.production.example .env
go run cmd/api/main.go
# Server berjalan di http://localhost:8081
```

### 4. Frontend Client
```bash
cd frontend
pnpm install
pnpm dev
# Client berjalan di http://localhost:5175
```

---

## 🧪 Pengujian Otomatis

Jalankan seluruh rangkaian 32 skenario pengujian (integrasi, costing, otentikasi, security audit):
```bash
./run_tests.sh
```

---

## 📄 Lisensi
Hak Cipta © 2026 Dunia Snack. All rights reserved.
