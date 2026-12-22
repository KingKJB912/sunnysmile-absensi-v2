# Audit & Status — SunnySmile Go

> Ringkasan terbaru: [docs/OPERASIONAL.md](OPERASIONAL.md) dan [docs/INDEX.md](INDEX.md).

Tanggal: 2026-12-18  
Lingkup: Fase A + B + C (dashboard lengkap sebelum uji USB ESP32).

## 1. Stack & database

- Go stdlib + `pgx/v5` (SimpleProtocol) + bcrypt; `html/template` + vanilla JS + CSS embedded.
- Supabase PostgreSQL Transaction Pooler (6543), timezone `Asia/Jakarta`, `search_path=public`.
- Migrasi applied: `001_init.sql`, `002_admin_dashboard.sql`, `003_schedule_holidays.sql`.
- Tabel: `admins`, `sessions`, `staff`, `attendance_logs`, `clinic_settings`, `devices`,
  `audit_logs`, `work_schedules`, `holidays`, `schema_migrations`.

## 2. Fitur selesai

### Fase A — fondasi & keamanan
- Left sidebar responsif, topbar, drawer mobile, 12 menu.
- `/admin/security`: profil, ganti password in-app (min 12, bcrypt 12), cabut sesi,
  cabut semua sesi lain; semua sesi lama dicabut saat password berubah.
- Audit log helper + halaman audit.
- Migrasi 002.

### Fase B — operasional harian
- Dashboard live SSE `/api/events` (tap/register/device) + reload ter-debounce.
- Karyawan: search, filter aktif/nonaktif, pagination, detail, ganti kartu,
  soft delete (`deleted_at`, riwayat tetap).
- Kartu RFID: pending SSE, daftarkan staf baru + kartu, pasangkan ke staf lama,
  buang pending, mode ENROLL/ABSEN.
- Absensi: filter tanggal/status/cari, daftar belum tercatat, koreksi jam,
  input sakit/izin/cuti, hapus catatan.

### Fase C — jadwal, rekap, sistem
- Perangkat: list, status online ≤30 detik, edit, mode toggle, heartbeat.
- Jadwal kerja per tanggal (kerja/libur, jam mulai/selesai), minggu prev/next.
- Hari libur per tahun.
- Rekap bulanan: jadwal, hadir, sakit, izin, cuti, **ALPHA**, kehadiran %,
  terlambat, pulang cepat, total jam; CSV + BOM.
- ALPHA = jadwal kerja ≤ hari ini − (hadir+sakit+izin+cuti), hari libur dikecualikan.
- Jadwal per tanggal menang atas jam klinik default saat menilai telat/pulang cepat.
- Pengaturan klinik (nama/alamat/telepon/ttd) + jam kerja.
- Status sistem: DB ping/latency, uptime, Go, OS, migrasi, device online, pending.
- Audit log UI (200 aksi terakhir).

## 3. Hasil uji

| Uji | Hasil |
|---|---|
| Migrasi 002 + 003 | applied |
| Login + semua halaman sidebar | 200 |
| Ganti password lama→baru→lama | 303; login lama 401, baru 303 |
| Cabut sesi / revoke others | sesi invalid, tersisa 1 |
| Profil admin | 303 |
| Kartu: staf baru + assign + soft delete | 303, `deleted_at` terisi |
| Kartu reassign | UID berubah |
| Schedule save 4 hari + holiday | 303 |
| Rekap alpha | jadwal 3, hadir 2, alpha 1, rate 66.7% |
| Holiday 16 Des | tidak dihitung sebagai jadwal |
| Jadwal 07:00–16:00 + koreksi 08:00–15:00 | telat 30+841, cepat 60, jam 7.00 |
| Device save + mode enroll/absen | 303, endpoint publik mengikuti |
| SSE `/api/events` | `hello` + `tap` diterima |
| SSE register | event `card` diterima |
| `go vet` | bersih |
| `go test -race` | hijau |
| Binary | Linux 13.7 MB · Windows ±14 MB |

## 4. Temuan & risiko tersisa

| Prioritas | Temuan | Rekomendasi |
|---|---|---|
| Tinggi | Password WiFi & device secret plaintext di `debugging.md` / `config.h` | rotasi sebelum repo dibagikan |
| Tinggi | `DEVICE_KEY_LEGACY` aktif | nonaktifkan setelah flash ulang |
| Sedang | `/enroll` & `POST /device/:id/mode` menerima `X-Device-Id` tanpa key | tutup setelah firmware baru |
| Sedang | Belum ada multi-admin/role UI | kolom `role` sudah siap |
| Rendah | SSE pending di memori (single instance) | Redis/tabel bila multi-instance |
| Rendah | Audit belum menyimpan before/after JSON | tambah bila perlu forensik |
| Rendah | Rekap menampilkan staf soft-deleted dengan 0 | bisa difilter bila diinginkan |

## 5. Kredensial

- `docs/KREDENSIAL_ADMIN.md` (gitignored).
- `.env` / `URI_Supabase.txt`.
- File lama: `untuk projek password.txt`, `firmware/esp32-absensi/src/config.h`,
  `debugging.md`, `README Instructions.txt`.
- Pola aman: `*.pem`, `*.key`, `*.p12`, `*.jks`, `id_rsa*`, `credentials*.json`.

## 5b. Uji ESP32 (18 Des 2026)

- COM3 CP210x, ESP32 IP `192.168.137.194`, server Go `:8080` (uji lokal).
- Boot: LCD 0x27, RFID 0x92, WiFi connect, `/health` 200, mode ENROLL remote.
- Tap kartu UID `7C11DE05` → enroll 200 → staf **Angelina Christy** (id 6).
- Mode ABSEN → tap masuk 200, `late_minutes=884`; tap kedua → `dup`, LCD `Sudah absen`.
- Detail: `docs/UJI-ESP32.md` (berisi nama/UID, gitignored).
- Screenshot: `docs/evidence/` (gitignored).

**Temuan baru:** antrian offline lama ESP32 sempat memunculkan baris `2026-12-09` saat flush;
baris sudah dibersihkan. Risiko: jam/antrian lama bisa membuat baris backdate. Bersihkan
LittleFS `/queue.txt` sebelum produksi.

## 6. Berikutnya

- Verifikasi final (Tahap 4) dan uji USB ESP32:
  - `API_URL` → `http://IP_LAPTOP:8080/scan`
  - `DEVICE_SECRET` = `DEVICE_KEY` (atau legacy aktif)
  - cek Serial Monitor, `/health`, tap, mode ENROLL, LCD 2×16.
