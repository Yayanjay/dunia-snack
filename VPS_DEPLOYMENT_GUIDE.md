# Panduan Lengkap Deployment & Ekspos VPS — Dunia Snack ERP

Dokumen ini adalah panduan teknis operasional untuk mendistribusikan, mengamankan, dan mengekspos sistem **Dunia Snack ERP** ke server VPS (Virtual Private Server) berbasis Linux (Ubuntu 22.04 / 24.04 LTS).

---

## 1. Topologi Arsitektur Produksi

Arsitektur produksi menggunakan kontainerisasi terisolasi dengan pola *same-origin reverse proxy*. Basis data PostgreSQL dan Go Backend berada di jaringan privat internal (`snack_internal`) dan **tidak diekspos langsung ke internet publik**.

```mermaid
graph TD
    Client["📱 Browser Kasir & Laptop Owner<br/>(Internet Publik)"]
    
    subgraph VPS["🖥️ Server VPS (Ubuntu Linux)"]
        subgraph Firewall["🛡️ Host UFW Firewall"]
            P22["Port 22 (SSH)"]
            P80["Port 80 (HTTP)"]
            P443["Port 443 (HTTPS)"]
        end
        
        subgraph DockerBridge["🐳 Docker Network: snack_internal (Isolasi Penuh)"]
            Nginx["🌐 Nginx Web Server (dunia_snack_frontend)<br/>- Port 80/443 Terbuka<br/>- Serves Svelte PWA Static Assets<br/>- Security Headers & Gzip<br/>- Proxy /api/* ke Backend"]
            
            Backend["⚙️ Go Chi API (dunia_snack_backend)<br/>- Internal Port :8081 (Privat)<br/>- 1MB DoS Body Limiter<br/>- Parameterized Raw SQL Engine"]
            
            DB[("🐘 PostgreSQL 16 (dunia_snack_postgres)<br/>- Internal Port :5432 (Privat)<br/>- Volume: pgdata<br/>- Zero Public Port Binding")]
        end
        
        BackupCron["⏱️ Cron Backup Harian<br/>(deploy/scripts/backup-db.sh)"]
    end

    Client -->|HTTPS / HTTP| Firewall
    Firewall --> Nginx
    Nginx -->|SPA Static HTML/JS| Client
    Nginx -->|Reverse Proxy /api/*| Backend
    Backend -->|Internal pgx/v5 Pool| DB
    BackupCron -.->|pg_dump harian| DB
```

---

## 2. Hardening Keamanan Sebelum Ekspos Publik

Sesuai hasil audit keamanan tim AppSec (**SEC-001** dan **SEC-003**), mengekspos aplikasi ke internet publik wajib mematuhi standar berikut:

1. **Isolasi Port Database (Zero Public Exposure):**
   - Port default Postgres (`5432` / `5434`) **tidak di-bind** ke `0.0.0.0` host. Hanya kontainer `backend` yang dapat berkomunikasi dengan database melalui DNS internal Docker.
2. **Reverse Proxy Same-Origin (`/api`):**
   - Frontend memanggil `/api` secara relatif, sehingga tidak memerlukan wildcard CORS dan kebal dari pemblokiran *mixed-content* browser.
3. **HTTP Security Headers (SEC-001):**
   - Nginx otomatis menyuntikkan header: `X-Frame-Options: SAMEORIGIN`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, dan `Permissions-Policy`.
4. **DoS & Request Body Limiter:**
   - Dibatasi maksimum **1MB** di level Nginx (`client_max_body_size 1M;`) dan di level Go middleware (`http.MaxBytesReader`).
5. **Kredensial & Secret Kuat:**
   - Wajib mengganti password database dan `APP_SECRET` bawaan sebelum kontainer pertama kali dinyalakan.

---

## 3. Persyaratan Server VPS

- **Spesifikasi Minimum:** 1 vCPU, 1 GB RAM, 20 GB Disk (DigitalOcean Droplet, Hetzner, AWS EC2 t4g.small, Linode, atau VPS lokal).
- **Sistem Operasi Rekomendasi:** Ubuntu 22.04 LTS atau 24.04 LTS 64-bit.
- **Akses:** Akun `root` atau user dengan hak akses `sudo`.

---

## 4. Langkah-Langkah Deployment (Step-by-Step)

### Langkah 1: Persiapan Server & Instalasi Docker

Jalankan perintah berikut di terminal VPS:

```bash
# 1. Update paket server
sudo apt update && sudo apt upgrade -y

# 2. Pasang dependensi dan Docker Engine resmi
sudo apt install -y curl git ufw fail2ban
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# 3. Masukkan user saat ini ke grup docker (agar tidak perlu sudo)
sudo usermod -aG docker $USER
newgrp docker
```

---

### Langkah 2: Konfigurasi Firewall VPS (UFW)

Kunci semua port yang tidak diperlukan agar database dan internal service terlindung:

```bash
# Izinkan SSH, HTTP, dan HTTPS saja
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow 22/tcp comment 'SSH'
sudo ufw allow 80/tcp comment 'HTTP'
sudo ufw allow 443/tcp comment 'HTTPS'

# Aktifkan firewall
sudo ufw enable
sudo ufw status verbose
```

---

### Langkah 3: Clone Repository & Konfigurasi Environment

```bash
# 1. Masuk ke direktori aplikasi
cd /opt
sudo git clone <URL_REPOSITORY_ANDA> dunia-snack-erp
sudo chown -R $USER:$USER dunia-snack-erp
cd dunia-snack-erp

# 2. Buat file .env dari template produksi
cp .env.production.example .env

# 3. Edit .env dan masukkan password serta secret yang kuat
nano .env
```

Pastikan mengisi parameter berikut di `.env`:
```ini
POSTGRES_USER=dunia_admin
POSTGRES_PASSWORD=<BUAT_PASSWORD_ACAK_PANJANG_MIN_24_KARAKTER>
POSTGRES_DB=dunia_snack_prod
ENV=production
APP_PIN=123456
APP_SECRET=<GENERATE_VIA_COMMAND: openssl rand -hex 32>
```

---

### Langkah 4: Build & Jalankan Kontainer Produksi

Jalankan perintah Docker Compose produksi satu langkah:

```bash
# Build seluruh image (Go static binary & Svelte Vite SPA) dan jalankan
docker compose -f docker-compose.prod.yml up -d --build
```

Verifikasi bahwa ketiga kontainer berjalan dan berstatus `healthy`:

```bash
docker compose -f docker-compose.prod.yml ps
```

*Output yang diharapkan:*
```text
NAME                   IMAGE                  COMMAND                  SERVICE    STATUS
dunia_snack_postgres   postgres:16-alpine     "docker-entrypoint.s…"   postgres   Up (healthy)
dunia_snack_backend    dunia-snack-backend    "/app/bin/api"           backend    Up (healthy)
dunia_snack_frontend   dunia-snack-frontend   "nginx -g 'daemon of…"   frontend   Up (healthy)
```

Periksa log database untuk memastikan migrasi schema otomatis berjalan sukses:
```bash
docker logs dunia_snack_postgres | grep "Init-DB"
```

Aplikasi kini telah aktif di `http://<IP_VPS_ANDA>/`!

---

## 5. Opsi Mengaktifkan HTTPS Domain (SSL Gratis)

Untuk penggunaan kasir dan operasional multi-cabang, sangat disarankan menggunakan domain dengan HTTPS (enkripsi gembok hijau).

### Opsi A: Menggunakan Caddy (Paling Otomatis — Rekomendasi)
Jika Anda mengarahkan domain (misal: `snack.tokoanda.com`) ke IP VPS, pasang Caddy langsung di VPS:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy -y
```

Ubah port `docker-compose.prod.yml` frontend menjadi `8080:80`, lalu tulis `/etc/caddy/Caddyfile`:
```caddy
snack.tokoanda.com {
    reverse_proxy localhost:8080
}
```
Reload Caddy (`sudo systemctl reload caddy`), dan SSL Let's Encrypt aktif otomatis 100%!

### Opsi B: Menggunakan Cloudflare Tunnel (Tanpa Buka Port di VPS)
Jika Anda tidak ingin mengekspos IP VPS ke publik:
1. Pasang `cloudflared` di VPS.
2. Arahkan hostname Cloudflare Tunnel ke `http://localhost:80`.
3. Keuntungan: Bebas dari serangan DDoS dan scanning bot internet.

---

## 6. Pemeliharaan & Backup Otomatis

### Mengaktifkan Backup Database Otomatis (Cron)
Jalankan backup harian otomatis setiap pukul 02:00 malam:

```bash
# Buka crontab
crontab -e

# Tambahkan baris berikut di bagian paling bawah:
0 2 * * * /opt/dunia-snack-erp/deploy/scripts/backup-db.sh >> /var/log/dunia_snack_backup.log 2>&1
```

### Memeriksa Log Aplikasi
```bash
# Log Nginx Frontend
docker logs -f dunia_snack_frontend

# Log Go Backend API
docker logs -f dunia_snack_backend
```

### Cara Update Versi Baru (Zero-Downtime Deployment)
Setiap kali ada pembaruan kode:
```bash
cd /opt/dunia-snack-erp
git pull origin main
docker compose -f docker-compose.prod.yml up -d --build
```
Docker Compose akan me-rebuild image baru dan me-reload kontainer secara otomatis tanpa menghapus data volume PostgreSQL.
