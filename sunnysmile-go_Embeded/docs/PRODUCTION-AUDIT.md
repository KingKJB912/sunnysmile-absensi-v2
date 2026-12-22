# Audit Produksi — 2026-12-19

> Ringkasan operasional: [OPERASIONAL.md](OPERASIONAL.md).

## URL

- Landing: https://sunnysmile-klinik.web.id/
- Login admin: https://sunnysmile-klinik.web.id/login
- Kiosk: https://sunnysmile-klinik.web.id/?kiosk=1
- www: https://www.sunnysmile-klinik.web.id/
- Health: https://sunnysmile-klinik.web.id/healthz

## VPS

- Host `43.173.28.89`, Ubuntu 24.04.5, 2 vCPU, 3.6 GB RAM, 46 GB free
- Nginx + Certbot; situs lama `dboindonesia.web.id` tetap 200
- Aplikasi: `/opt/sunnysmile`, service `sunnysmile`, port **8080**
- MemoryMax 96M; RSS terukur **22.5 MB**
- UFW 22/80/443

## Fitur produksi

- Landing publik + device online/offline + timer + kiosk
- Login admin cookie + sesi
- Staf + jabatan/NIP + soft delete + ganti kartu
- Kartu RFID SSE + mode alat
- Absensi + koreksi + sakit/izin/cuti
- Jadwal + hari libur + alpha
- Rekap bulanan + CSV + **Excel .xlsx asli**
- **Hapus rekap bulan ini** (attendance logs bulan tersebut)
- Audit log **200 terakhir**
- Perangkat + status sistem
- Keepalive Supabase cron tiap 3 hari

## SSL

- Cert `sunnysmile-klinik.web.id` mencakup **apex + www**
- Expiry 2027-03-19 (89 hari)
- `certbot renew --dry-run` **sukses**
- HTTPS apex/www **200**

## Keepalive Supabase

- Cron `/etc/cron.d/sunnysmile-keepalive`
- Jadwal: `0 3 */3 * *` (03:00, tiap 3 hari)
- Script: `/opt/sunnysmile/keepalive.sh`
- Manual: **Supabase keepalive OK**
- Ini mencegah pause inactivity, bukan backup/outage.

## Device key

- `DEVICE_KEY` baru: **32 karakter** (tidak ditampilkan)
- `DEVICE_KEY_LEGACY`: **0** (dimatikan)
- Firmware sudah di-flash dengan key baru + `https://.../scan`
- Test API:
  - tanpa key → **401**
  - key benar + UID tak dikenal → **404** (key valid)
- Device online, `last_seen` < 30 detik

## Data

- Staf: **0**
- Attendance: **0**
- Jadwal: **0**
- Hari libur: **0**
- Audit log: **1** (aksi hapus rekap uji)
- Admin: **1**
- Data lama sudah dihapus sebelum hosting.

## Backup

- `/opt/sunnysmile/sunnysmile.bak-20261219`
- `/etc/sunnysmile/env.bak-20261219`
- `/etc/nginx/sites-available/sunnysmile.bak-20261219`
- Firmware: `C:\Users\Pongo\Downloads\sunnysmile-firmware-backup-2026-12-19.zip`

## Screenshot & Excel

- `docs/evidence/10-landing-production.png`
- `11-login-production.png`
- `12-dashboard-production.png`
- `13-report-production.png`
- `14-rekap-production.xlsx` (valid, ada sheet)
- `15-audit-production.png`
- `16-system-production.png`

## Catatan

- Long press pulang sudah ada di firmware; perilaku fisik sudah diuji sebelumnya.
- Excel menghasilkan `.xlsx` asli; CSV tetap tersedia.
- Hapus rekap hanya menghapus absensi bulan tersebut, bukan staf/jadwal.
- `dboindonesia.web.id` tidak diubah.
