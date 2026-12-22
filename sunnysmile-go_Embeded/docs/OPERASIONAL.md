# Operasional — Runbook Harian & Keamanan

Status: produksi. Usecase: UC12. Gabungan audit & kesiapan VPS lama.

## 1. Cek harian (2 menit)

```bash
curl -fsS https://sunnysmile-klinik.web.id/healthz
sudo systemctl status sunnysmile --no-pager
sudo journalctl -u sunnysmile --since "24 hours ago" | grep -i error
```

Di web: `/admin/system` (DB, device online, pending) dan `/admin` (tap terbaru).

## 2. Kalau alat tidak mencatat

1. Lihat LCD:
   - `Offline (Queued)` → jaringan/ server.
   - `HTTP Err 401` → secret.
   - `Kartu blm daftar` → UID belum ada.
2. Cek `/admin/devices` → `last_seen` (online ≤30 detik).
3. Cek `/admin/system` → DB.
4. Cek `/healthz` dari luar.
5. Cek Serial Monitor (butuh buka kotak + USB).

## 3. Kalau dashboard tidak update

- Muat ulang halaman; cek SSE `/api/events` (Network tab).
- SSE disimpan di memori; restart service akan memutus koneksi (browser reconnect).
- Jika multi-instance: SSE tidak sinkron — jangan jalankan >1 instance.

## 4. Rutin

| Frekuensi | Tugas |
|---|---|
| Harian | cek alat & health, lihat tap |
| Mingguan | cek `/admin/audit`, jadwal minggu depan |
| Bulanan | rekap + export, cek disk & memory |
| 3 hari | cron keepalive Supabase (otomatis) |
| 90 hari | `certbot renew --dry-run` |
| Sesuai | rotasi `DEVICE_KEY`, backup & restore test |

## 5. Checklist keamanan

- [ ] `DEVICE_KEY_LEGACY` kosong di produksi.
- [ ] Password admin ≠ default, diganti via `/admin/security`.
- [ ] `/etc/sunnysmile/env` mode 600.
- [ ] SSH key + non-root; password login nonaktif.
- [ ] UFW hanya 22/80/443.
- [ ] `.env`, `config.h`, `KREDENSIAL_*`, `evidence/` tidak masuk repo.
- [ ] Password WiFi/device secret pernah bocor di file lama → rotasi.
- [ ] Pin CA di firmware (rencana) untuk mengganti `setInsecure()`.

## 6. Risiko tersisa (dari audit)

| Prioritas | Temuan | Rekomendasi |
|---|---|---|
| Tinggi | WiFi/secret pernah plaintext di `debugging.md`/`config.h` | rotasi sebelum repo dibagikan |
| Sedang | `/enroll` & `POST /device/{id}/mode` terima `X-Device-Id` tanpa key | tutup setelah semua firmware baru |
| Sedang | Belum ada multi-admin/role UI | kolom `role` siap |
| Rendah | SSE di memori (single instance) | Redis/tabel bila multi-instance |
| Rendah | Audit belum before/after JSON | tambah bila perlu forensik |
| Rendah | Rekap menampilkan staf soft-deleted 0 | filter bila diinginkan |

## 6b. Kebijakan hapus staf

- **Nonaktifkan** (`/admin/staff` → Status = Nonaktif): baris tetap, riwayat aman.
- **Hapus permanen**: `DELETE` baris staf + cascade `attendance_logs` & `work_schedules`.
  Wajib ketik ulang UID; dicatat di audit beserta jumlah riwayat yang ikut terhapus.
- Sebelum hapus permanen: export rekap bulan terkait bila riwayatnya masih dibutuhkan.
- UID staf yang dihapus bebas dipakai ulang (`staff_uid_active_key`, partial unique index,
  migration `006_staff_uid_reuse.sql`).
- Staf lama yang sudah soft-deleted sebelum migration 006 tidak muncul di daftar;
  purge manual: `DELETE FROM staff WHERE id IN (...)` setelah cek riwayatnya.

## 7. Backup & restore

- DB: backup otomatis Supabase; uji restore manual berkala.
- Binary: simpan `.bak-YYYYMMDD` di `/opt/sunnysmile`.
- Env: `cp /etc/sunnysmile/env /etc/sunnysmile/env.bak-YYYYMMDD`.
- Firmware: simpan zip `config.h` + `platformio.ini` di mesin lokal (bukan repo).

## 8. Kredensial

- `docs/KREDENSIAL_ADMIN.md`, `docs/KREDENSIAL_VPS.md` — **gitignored**.
- `.env`, `URI_Supabase.txt`, `firmware/esp32-absensi/src/config.h` — **gitignored**.
- Jangan pernah menaruh password SSH di folder repo.

## 9. Status produksi (19 Des 2026)

- VPS 2 vCPU / 3.6 GB, Ubuntu 24.04.5, 46 GB free.
- Binary `/opt/sunnysmile/sunnysmile`, port 8080, Nginx + Certbot.
- Cert apex + www valid s.d. 2027-03-19; renew dry-run sukses.
- Data lama dihapus sebelum hosting; staf/attendance/jadwal = 0 saat itu.
- Firmware produksi: `https://.../scan`, key 32 karakter, legacy dimatikan.
