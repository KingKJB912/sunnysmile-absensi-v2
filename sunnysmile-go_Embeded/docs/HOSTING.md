# Hosting — VPS, Domain, TLS

Status: **sudah live** di `https://sunnysmile-klinik.web.id` (19 Des 2026).
Usecase: UC12. File deploy ada di `deploy/`.

## 1. Arsitektur produksi

```
Internet → Nginx :443 (Certbot) → Go :8080 (127.0.0.1) → Supabase pooler
```

- Database tetap Supabase (tidak ada PostgreSQL lokal).
- Nginx yang sudah ada dipakai ulang (jangan sentuh situs lain di port 3000).
- MemoryMax service 96 MB; RSS terukur ±22 MB.

## 2. Spesifikasi

| Item | Nilai |
|---|---|
| VPS | Ubuntu 24.04, 1 vCPU, RAM 1 GB (min 512 MB) |
| Disk | 20 GB |
| Region | Jakarta/Singapore |
| Port | 22, 80, 443 (UFW) |
| Binary | Linux amd64, ±14 MB |

## 3. DNS

```
sunnysmile-klinik.web.id      A   <IP_VPS>
www.sunnysmile-klinik.web.id  A   <IP_VPS>
```

Tunggu propagasi sebelum Certbot.

## 4. Build & upload

```powershell
cd D:\Sunnysmile_Embeded_Project\sunnysmile-go_Embeded
.\deploy\build-linux.ps1
scp -r .\deploy ubuntu@<IP_VPS>:/tmp/sunnysmile-deploy
```

## 5. Environment

```bash
sudo mkdir -p /etc/sunnysmile
sudo cp /tmp/sunnysmile-deploy/env.example /etc/sunnysmile/env
sudo chmod 600 /etc/sunnysmile/env
sudo nano /etc/sunnysmile/env
```

```ini
PORT=8080
DATABASE_URL=postgresql://postgres.<ref>:<password>@...pooler.supabase.com:6543/postgres?sslmode=require
SESSION_TTL_HOURS=8
DEVICE_KEY=<key-panjang>
DEVICE_KEY_LEGACY=
ADMIN_USERNAME=admin
ADMIN_PASSWORD=<min-12>
```

`env.example` di `deploy/` **bukan** kredensial asli.

## 6. Install service + Nginx

```bash
cd /tmp/sunnysmile-deploy
sudo bash install.sh sunnysmile-klinik.web.id /tmp/sunnysmile-deploy/sunnysmile
```

Script membuat user `sunnysmile`, memasang binary ke `/opt/sunnysmile`,
systemd unit, Nginx site, lalu `nginx -t` + reload.

```bash
sudo systemctl status sunnysmile --no-pager
curl -fsS http://127.0.0.1:8080/healthz
```

## 7. Seed admin

```bash
sudo -u sunnysmile bash -c 'set -a; . /etc/sunnysmile/env; set +a; /opt/sunnysmile/sunnysmile -seed-admin'
```

## 8. TLS

```bash
sudo certbot --nginx -d sunnysmile-klinik.web.id -d www.sunnysmile-klinik.web.id --redirect
sudo nginx -t && sudo systemctl reload nginx
curl -fsS https://sunnysmile-klinik.web.id/healthz
```

Renew otomatis; uji: `sudo certbot renew --dry-run`.

## 9. Keepalive Supabase

Installer memasang `/opt/sunnysmile/keepalive.sh` + cron
`0 3 */3 * *`. Ini mencegah Supabase free pause karena inactivity —
**bukan** backup.

```bash
sudo /opt/sunnysmile/keepalive.sh   # → Supabase keepalive OK
```

## 10. Update aplikasi

```powershell
.\deploy\build-linux.ps1
scp .\deploy\sunnysmile ubuntu@<IP_VPS>:/tmp/sunnysmile-new
```

```bash
sudo install -m 755 /tmp/sunnysmile-new /opt/sunnysmile/sunnysmile
sudo systemctl restart sunnysmile
curl -fsS http://127.0.0.1:8080/healthz
```

Simpan binary lama sebagai `.bak-YYYYMMDD`.

## 11. Firmware produksi

```c
#define API_URL "https://sunnysmile-klinik.web.id/scan"
#define DEVICE_SECRET "<DEVICE_KEY produksi>"
```

Setelah semua alat di-flash ulang: kosongkan `DEVICE_KEY_LEGACY` → restart.

## 12. Verifikasi pasca-deploy

- `/healthz` 200
- login admin berhasil
- `/admin/system` DB OK, device online
- tap kartu tercatat
- `journalctl -u sunnysmile -f` tanpa warning
- situs lain di VPS tetap 200

## 13. Rollback

1. `sudo systemctl stop sunnysmile`.
2. Kembalikan binary `.bak-*` ke `/opt/sunnysmile/sunnysmile`.
3. `sudo systemctl start sunnysmile`; cek `/healthz`.
4. Migrasi bersifat additive; rollback kode tanpa rollback DB aman selama
   tidak ada perubahan skema destruktif.

## 14. Keamanan hosting

- SSH key (bukan password), user non-root.
- `/etc/sunnysmile/env` mode 600, tidak di repo.
- `DEVICE_KEY_LEGACY` segera dikosongkan.
- Backup Supabase otomatis; uji restore berkala.
- Jangan taruh kredensial di `deploy/`.
