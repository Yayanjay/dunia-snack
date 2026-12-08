# Dunia Snack ERP v2.1 — Product Requirements Document

## 1. Tujuan & Cakupan Sistem
Dunia Snack ERP v2.1 adalah sistem POS & ERP mikro untuk usaha **kulakan curah, repacking kemasan retail, penjualan langsung di meja kantor, dan rekonsiliasi Meja Kejujuran (*Honesty Store*)** yang fokus tanpa *bloat*:

1. **Pre-Jualan (Laptop / Desktop Backoffice):** Kulakan multi-pack (`pack_weight_grams × pack_qty + shipping_cost`), restok bahan kemasan (*weighted average*), sesi repacking 1 layar dengan *weight-proportional HPP*, dan manajemen resep kemasan (BOM).
2. **Saat Jualan (HP & Laptop):** Kasir < 5 detik (`CASH`, `QRIS`, `TRANSFER`, channel `DIRECT` / `HONESTY_BOX`), idempotensi transaksi, same-day *void*, dan tombol cepat 2-tap `Ngemil / Rusak` pada harga HPP.
3. **Post-Jualan & Tutup Meja (HP Ringkas & Laptop Lengkap):** *Stock opname* dengan pembagian *Terjual Kejujuran vs Hilang (Shrinkage)*, P&L Waterfall (`Gross Income` → `COGS` → `Gross Profit` → `Loss & Prive` → `Net Income`), rekap metode pembayaran, valuasi aset stok, serta alert stok tipis.

---

## 2. Navigasi Hybrid (Laptop vs HP)

- **Laptop / Desktop (`>= 900px`):** Sidebar kiri expandable berisi **Kasir** (`Point of Sale`, `Riwayat Penjualan`), **Produksi** (`Kulakan & Kemasan`, `Repack & HPP`), **Inventaris** (`Stok & Tutup Meja`, `Katalog & Resep BOM`), **Laporan Laba & Stok**, serta pintasan `Ngemil / Rusak`.
- **Mobile / HP (`< 900px`):** Fokus operasional toko/kasir customer saja dengan **3 tab bawah** (`Kasir`, `Stok Meja`, `Ringkasan`) + tombol header `Riwayat` & `Ngemil`. Seluruh menu backoffice (`Kulakan`, `Repack`, `Katalog`) disembunyikan di HP.

---

## 3. Aturan Bisnis & Integritas Data

- **Zero Float / Exact Decimal:** Nilai rupiah disimpan sebagai `INTEGER`, berat sebagai `INTEGER` (gram), tarif satuan (`cost_per_gram`, `avg_unit_cost`) disimpan sebagai `TEXT` desimal persis dan dihitung menggunakan `shopspring/decimal` di Go.
- **Anti-Double-Counting Waste Repack:** Remah/susut timbangan saat repacking (`waste_weight_grams`) terserap langsung ke HPP pack hasil timbang (`(weight_used - owner_tasting_grams) * cost_per_gram`), bukan dicatat ulang sebagai kerugian di `stock_adjustments`. Icip owner (`owner_tasting_grams`) dipisah dan dicatat sebagai `OWNER_CONSUMPTION`.
- **No Negative Stock & ACID SQLite:** Seluruh mutasi stok dijalankan dalam transaksi SQLite `BEGIN IMMEDIATE` dengan `PRAGMA foreign_keys = ON`.
- **No Native Dialogs:** Konfirmasi pembatalan transaksi (*void*), `Ngemil / Rusak`, dan feedback memakai komponen UI kustom tanpa `alert()`, `confirm()`, atau `prompt()`.
