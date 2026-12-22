# Deploy SunnySmile ke VPS Helipod

> **Status: sudah deployed 19 Des 2026** → https://sunnysmile-klinik.web.id
> Runbook utama: ***[docs/HOSTING.md](../docs/HOSTING.md)***. File ini menyimpan langkah install.

## Hasil audit VPS (19 Des 2026)

- Host: `43.173.28.89`, Ubuntu 24.04.5, 2 vCPU, 3.6 GB RAM, 46 GB free.
- Nginx 1.24 + Certbot aktif; port 80/443.
- Situs lama: `dboindonesia.web.id` → `127.0.0.1:3000` (Next.js via PM2, `dbo-portal`).
- UFW aktif: 22, 80, 443.
- Port 8080 **kosong** — dipakai SunnySmile.
- Jangan sentuh site `dbo` atau port 3000.

## 1. DNS

Buat A record:

```
__DOMAIN__  A  43.173.28.89
```

Ganti `__DOMAIN__` dengan domain yang Anda beli. Tunggu propagasi.

## 2. Build binary (Windows)

```powershell
cd D:\Sunnysmile_Embeded_Project\sunnysmile-go_Embeded
.\deploy\build-linux.ps1
```

Hasil: `deploy/sunnysmile` (Linux amd64, ±13.8 MB).

## 3. Upload

Dari PowerShell:

```powershell
scp -r .\deploy ubuntu@43.173.28.89:/tmp/sunnysmile-deploy
```

## 4. Siapkan environment

Di VPS:

```bash
sudo mkdir -p /etc/sunnysmile
sudo cp /tmp/sunnysmile-deploy/env.example /etc/sunnysmile/env
sudo chmod 600 /etc/sunnysmile/env
sudo nano /etc/sunnysmile/env
```

Isi minimal:

```ini
PORT=8080
DATABASE_URL=postgresql://postgres.<ref>:<password>@aws-1-ap-southeast-1.pooler.supabase.com:6543/postgres?sslmode=require
DEVICE_KEY=<key-baru-panjang>
DEVICE_KEY_LEGACY=
SESSION_TTL_HOURS=8
ADMIN_USERNAME=admin
ADMIN_PASSWORD=<password-awal-min-12>
```

## 5. Install service + Nginx

```bash
cd /tmp/sunnysmile-deploy
sudo bash install.sh __DOMAIN__ /tmp/sunnysmile-deploy/sunnysmile
```

Script akan:
- membuat user `sunnysmile`,
- memasang binary ke `/opt/sunnysmile`,
- memasang systemd unit,
- memasang Nginx site `sunnysmile` (HTTP),
- `nginx -t`, enable service, reload Nginx.

Cek:

```bash
sudo systemctl status sunnysmile --no-pager
curl -fsS http://127.0.0.1:8080/healthz
```

## 6. Seed admin

```bash
sudo -u sunnysmile bash -c 'set -a; . /etc/sunnysmile/env; set +a; /opt/sunnysmile/sunnysmile -seed-admin'
```

Login: `http://__DOMAIN__/login` setelah TLS.

## 7. TLS Certbot

```bash
sudo certbot --nginx -d __DOMAIN__ --redirect
```

Certbot akan menambah 443 + redirect. Cek:

```bash
sudo nginx -t && sudo systemctl reload nginx
curl -fsS https://__DOMAIN__/healthz
```

## 8. Firmware

Ganti di `config.h` lalu flash ulang:

```c
#define API_URL "https://__DOMAIN__/scan"
#define DEVICE_SECRET "KEY_BARU_SAMA_DENGAN_DEVICE_KEY"
```

Setelah semua alat di-flash, hapus `DEVICE_KEY_LEGACY` dari env VPS.

## 8b. Keepalive Supabase

Installer memasang `/opt/sunnysmile/keepalive.sh` dan cron:

```cron
0 3 */3 * * root /opt/sunnysmile/keepalive.sh
```

Cek manual:

```bash
sudo /opt/sunnysmile/keepalive.sh
```

Cron ini mencegah Supabase free pause karena inactivity; bukan pengganti backup.

## 9. Verifikasi

- `https://__DOMAIN__/healthz` → 200
- login admin
- `/admin/system` → DB OK, device online
- tap kartu → absensi
- situs lama `dboindonesia.web.id` tetap 200
- `sudo journalctl -u sunnysmile -f`

## Catatan

- **Jangan** menaruh password SSH di folder ini.
- Certbot existing sudah punya cert `dboindonesia.web.id`; cert baru untuk domain baru.
- `MemoryMax=96M`; lihat `systemd-cgtop` setelah live.
- Backup Supabase otomatis; tidak ada Postgres lokal.
- Jika domain belum diarahkan, certbot akan gagal — jangan reload Nginx dengan config TLS setengah jadi.
