# Dunia Snack ERP v2.1 — Design System ("Monochrome Studio")

## 1. Filosofi Visual
Antarmuka mengusung mode **Operate** dengan gaya **Monochrome Studio** (*Apple / Square Terminal clarity*): UI utama dibuat netral menggunakan spektrum silver-putih hingga jet-black sehingga hanya **ilustrasi kemasan snack** dan **indikator finansial** (laba, metode pembayaran, peringatan stok, kehilangan) yang membawa warna.

---

## 2. Palet & Token Warna (`app.css`)

| Token | Nilai | Penggunaan |
|---|---|---|
| `--ds-bg` | `#F5F5F7` | Latar workspace utama (Desktop & Mobile) |
| `--ds-sidebar` | `#ECECEF` | Sidebar expandable Desktop (`1px solid rgba(17,17,17,0.08)`), item aktif pill `#FFFFFF` |
| `--ds-surface` | `#FFFFFF` | Kartu produk *standing pouch*, tabel katalog, panel analitik |
| `--ds-subtle` | `#FAFAFB` | Rail struk Kasir, rail kalkulasi HPP, panel BOM inline |
| `--ds-accent` | `#18181B` / `#27272A` | CTA utama, ring kartu terpilih, focus ring (`#FFFFFF` di dalam `.ds-dock`) |
| `--ds-ink` / `--ds-ink-2` / `--ds-ink-3` | `#111111` / `#52525B` / `#71717A` | Hirarki teks utama, sekunder, dan hint (angka pakai `tabular-nums`) |
| Profit / Tunai | `#15803D` (`#ECFDF3`) | Net Income, margin positif, metode `CASH`, bar aman |
| QRIS / Transfer | `#0369A1` / `#4F46E5` | Segmen donut chart & tombol `QRIS` / `TRANSFER` |
| Warning / Loss & Void | `#B45309` / `#DC2626` | Stok tipis, porsi remah, stok habis, selisih hilang, tombol `Void` |
| Pouch Stages | `#F7F3F1` / `#F7F5EE` / `#F5F1EF` | Panggung visual lembut di kartu SKU Kasir sesuai rasa snack |

---

## 3. Aturan Ergonomi & Anti-Slop
1. **Ilustrasi Standing Pouch Skala Ukuran:** Varian `<= 60g` ditampilkan lebih ringkas dibanding varian `> 60g` sehingga ukuran pack terbaca sekilas.
2. **Dock Terbalik Kontras Tinggi:** Bar checkout melayang di HP dan bar rekonsiliasi Opname memakai latar `#18181B` (`.ds-dock`) dengan tombol aksi utama putih `#FFFFFF` berteks `#111111`.
3. **Inline Progressive Disclosure:** Tambah kulakan karung, restok kemasan, dan edit resep BOM dibuka langsung di halaman Desktop tanpa modal bertumpuk. Modal hanya untuk global 2-tap `Ngemil / Rusak`, konfirmasi `Void`, dan checkout sheet di HP.
