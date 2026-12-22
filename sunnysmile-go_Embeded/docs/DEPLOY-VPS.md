# Deploy VPS — SunnySmile

> Runbook utama: **[HOSTING.md](HOSTING.md)**. File ini menyimpan catatan hasil deploy 19 Des 2026.

Tanggal: **19 Desember 2026**  
URL: **https://sunnysmile-klinik.web.id**

## Hasil

| Item | Nilai |
|---|---|
| VPS | `43.173.28.89` |
| OS / spec | Ubuntu 24.04.5, 2 vCPU, 3.6 GB RAM, 46 GB free |
| App | Go binary `/opt/sunnysmile/sunnysmile` |
| Service | `sunnysmile.service` (active, MemoryCurrent ±6.8 MB) |
| Port app | `127.0.0.1:8080` |
| Reverse proxy | Nginx existing → 8080 |
| TLS | Certbot, cert `sunnysmile-klinik.web.id`, valid s.d. 2027-03-19 |
| Database | Supabase pooler, timezone WIB |
| Situs lama | `dboindonesia.web.id` → `127.0.0.1:3000` (tidak diubah) |

## DNS

```
sunnysmile-klinik.web.id  A  43.173.28.89
```

`www` belum dibuat. Cukup apex untuk sekarang.

## Verifikasi

| Uji | Hasil |
|---|---|
| `https://.../healthz` | 200 |
| `http://.../login` | 301 → HTTPS |
| Login admin | 303, cookie `HttpOnly; Secure; SameSite=Lax` |
| `/admin`, `/admin/staff`, `/admin/security`, `/admin/system`, `/admin/report` | 200 |
| SSE `/api/events` | `hello` |
| Data staf Angelina/UID | tampil |
| `dboindonesia.web.id` | 200 |
| `nginx -t` | OK |
| `journalctl` warning | kosong |

## Operasional

```bash
sudo systemctl status sunnysmile --no-pager
sudo systemctl restart sunnysmile
sudo journalctl -u sunnysmile -f
curl -fsS https://sunnysmile-klinik.web.id/healthz
sudo nginx -t && sudo systemctl reload nginx
```

Env: `/etc/sunnysmile/env` (mode `600`).  
Kredensial VPS: `docs/KREDENSIAL_VPS.md` (gitignored, jangan push).

## Update aplikasi

```powershell
cd D:\Sunnysmile_Embeded_Project\sunnysmile-go_Embeded
.\deploy\build-linux.ps1
scp .\deploy\sunnysmile ubuntu@43.173.28.89:/tmp/sunnysmile-new
```

Di VPS:

```bash
sudo install -m 755 /tmp/sunnysmile-new /opt/sunnysmile/sunnysmile
sudo systemctl restart sunnysmile
curl -fsS http://127.0.0.1:8080/healthz
```

## Firmware ESP32 untuk VPS

Saat ini alat produksi sudah mengarah ke VPS:

```c
#define API_URL "https://sunnysmile-klinik.web.id/scan"
```

Untuk uji lokal (laptop), arahkan ke `http://IP_LAPTOP:8080/scan` lalu flash ulang.
Jangan campur alat produksi dan alat uji dengan `DEVICE_KEY` berbeda.

## Catatan keamanan

- SSH VPS masih **password** (file `auth ssh.txt`). Disarankan pasang SSH key dan
  nonaktifkan password login.
- `DEVICE_KEY_LEGACY` masih aktif agar alat lama tetap bisa diuji.
- Password admin sudah diganti dari default; ganti lagi di `/admin/security` bila perlu.
- Jangan commit `/etc/sunnysmile/env`, `docs/KREDENSIAL_VPS.md`, atau `auth ssh.txt`.
- Certbot renew otomatis; cek `sudo certbot renew --dry-run`.

## File lokal

- `deploy/` — systemd, Nginx, install, build, env example.
- `docs/KREDENSIAL_VPS.md` — kredensial (gitignored).
- `docs/evidence/`, `docs/UJI-ESP32.md` — bukti uji (gitignored).
