# SunnySmile Absensi — Go + Supabase

Satu binary Go: backend absensi RFID, halaman admin, landing publik, SSE, dan aset UI
ter-embed (`//go:embed`). Tanpa Node, tanpa Redis, tanpa MQTT.

Stack: **Go stdlib** + `github.com/jackc/pgx/v5` + `golang.org/x/crypto/bcrypt`.
Database: **Supabase PostgreSQL** (Transaction Pooler port 6543, simple protocol).
Produksi: <https://sunnysmile-klinik.web.id>.

## Dokumentasi

| Dokumen | Isi |
|---|---|
| [docs/INDEX.md](docs/INDEX.md) | Peta dokumen, file penting, usecase |
| [docs/ARSITEKTUR.md](docs/ARSITEKTUR.md) | Topologi & lapisan |
| [docs/FITUR.md](docs/FITUR.md) | Semua fitur + cara pakai |
| [docs/USECASE.md](docs/USECASE.md) | UC1–UC13 |
| [docs/DIAGRAMS.md](docs/DIAGRAMS.md) | Mermaid: arsitektur, wiring, sequence, ERD |
| [docs/HARDWARE-GUIDE.md](docs/HARDWARE-GUIDE.md) | Cara pakai alat dalam kotak |
| [docs/TUTORIAL.md](docs/TUTORIAL.md) | Setup lokal dari nol |
| [docs/HOSTING.md](docs/HOSTING.md) | VPS, Nginx, Certbot, update |
| [docs/API.md](docs/API.md) | Endpoint & kontrak |
| [docs/FIRMWARE.md](docs/FIRMWARE.md) | Build/flash ESP32 |
| [docs/OPERASIONAL.md](docs/OPERASIONAL.md) | Runbook & keamanan |
| [docs/COMMANDS.md](docs/COMMANDS.md) | Perintah CLI |
| [docs/WIFI-SETUP.md](docs/WIFI-SETUP.md) | Koneksi WiFi ESP32 |

## Struktur

```
cmd/server/            main, flag -seed-admin/-keepalive, graceful shutdown
internal/config/       env + .env, zona Asia/Jakarta
internal/db/           pgxpool + SimpleProtocol + runner migrasi
internal/domain/       model data
internal/repo/         query PostgreSQL
internal/service/      aturan telat/pulang cepat, anti double-tap
internal/sse/          hub kartu pending + event dashboard
internal/handler/      route, HTML template, JSON, CSV/XLSX
internal/middleware/   sesi admin, device key, cek Origin
migrations/            SQL embedded
web/                   template + CSS + JS, di-embed
deploy/                systemd, Nginx, install, build (hosting)
scripts/               smoke.sh / smoke.ps1
docs/                  dokumentasi
```

## 1. Setup Supabase

1. Buat project Supabase (region Singapore).
2. Salin **Transaction Pooler** connection string (port **6543**) dari
   *Project Settings → Database → Connection string*.
3. Buat `.env`:

```powershell
Copy-Item .env.example .env
notepad .env
```

Isi minimal:

```ini
DATABASE_URL=postgresql://postgres.<ref>:<password>@aws-0-ap-southeast-1.pooler.supabase.com:6543/postgres?sslmode=require
PORT=8080
SESSION_TTL_HOURS=8
DEVICE_KEY=key-panjang-baru
DEVICE_KEY_LEGACY=sunnysmile-dev-001   # agar firmware lama tidak perlu di-flash
ADMIN_USERNAME=admin
ADMIN_PASSWORD=password-minimal-12
```

> Jangan menambahkan `?pgbouncer=true` — aplikasi otomatis membuangnya.
> Jangan jalankan `ALTER DATABASE`; timezone di-set per koneksi
> (`RuntimeParams["timezone"]`) + `time.LoadLocation("Asia/Jakarta")` di Go.

## 2. Migrasi + admin pertama

```powershell
go run ./cmd/server -seed-admin
```

Membuat tabel `admins`, `sessions`, `staff`, `attendance_logs`, `clinic_settings`,
`devices`, `audit_logs`, `work_schedules`, `holidays` (idempotent), lalu
membuat/memperbarui admin dari `ADMIN_USERNAME` + `ADMIN_PASSWORD`.
Password di-hash bcrypt cost 12 (min 12 karakter).

## 3. Jalankan

```powershell
go run ./cmd/server
```

Buka **http://localhost:8080** → landing publik, lalu **/login** untuk admin.
Halaman: `/admin` (dashboard live), `/admin/staff` (Karyawan &amp; RFID),
`/admin/attendance`, `/admin/devices`, `/admin/schedule`, `/admin/holidays`,
`/admin/report`, `/admin/settings`, `/admin/security`, `/admin/audit`,
`/admin/system`. `/admin/cards` sekarang dialihkan (301) ke `/admin/staff`.
Ganti password di `/admin/security`, bukan lewat `.env`.

## 4. Firmware ESP32

Arahkan URL dan samakan secret:

```c
#define DEVICE_ID     "pintu-utama"
#define DEVICE_SECRET "sunnysmile-dev-001"   // samakan dengan DEVICE_KEY / DEVICE_KEY_LEGACY
#define API_URL       "http://192.168.137.1:8080/scan"
```

Endpoint yang didukung: lihat [docs/API.md](docs/API.md).

Aturan absensi:
- Tap pertama hari itu = **masuk**.
- Tap berikutnya = **pulang** bila ≥ 4 jam sejak masuk **atau** lewat jam pulang.
- Tap dalam cooldown (default 60 detik) diabaikan.
- `late_minutes = max(0, menit tap − (jam_masuk + toleransi))`.
- `early_minutes = max(0, jam_pulang − menit tap)`.
- Admin bisa menandai `sakit`, `izin`, `cuti` manual; tap tidak menimpa status itu.
- Semua parameter jam ada di `/admin/settings`.

## 5. Response scan (LCD 2×16)

```json
{
  "ok": true,
  "line1": "Aisyah Putri",
  "line2": "Masuk 08:20 +20",
  "nama": "Aisyah Putri",
  "status": "hadir",
  "terlambat_menit": 20,
  "pulang_cepat_menit": 0,
  "waktu_tercatat": "2026-12-18T08:20:00+07:00"
}
```

`line1`/`line2` dipotong maksimal 16 karakter.

## 6. Rekap & export

`/admin/report?month=2026-12` menampilkan hadir, sakit, izin, cuti, ALPHA,
hari terlambat, menit terlambat, pulang cepat, total jam kerja.
Tombol **CSV** dan **Excel (.xlsx)** memakai `encoding/csv` + BOM UTF-8 / xlsx asli.

## 7. Test & build

```powershell
go vet ./...
go test -race ./...
go build -trimpath -ldflags="-s -w" -o sunnysmile.exe ./cmd/server
```

Binary Linux (dari Windows):

```powershell
$env:CGO_ENABLED=0
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -trimpath -ldflags="-s -w" -o dist/sunnysmile ./cmd/server
```

Ukuran binary ±14 MB; RAM proses ±15–25 MB.

Smoke test (server hidup & admin sudah di-seed):

```powershell
$env:ADMIN_PASSWORD="PASSWORD_DARI_ENV"; $env:DEVICE_KEY="DEVICE_KEY"
.\scripts\smoke.ps1
```

## 8. Deploy ringkas (VPS)

systemd unit (MemoryMax 96M, Restart on-failure) + Nginx reverse proxy 8080 +
Certbot. Langkah lengkap: [docs/HOSTING.md](docs/HOSTING.md) dan `deploy/README.md`.

## 9. Kredensial & audit

File yang **tidak boleh di-commit** (sudah di `.gitignore` root):

- `.env`, `.env.*` (kecuali `.env.example`)
- `URI_Supabase.txt`
- `untuk projek password.txt`
- `firmware/esp32-absensi/src/config.h`
- `debugging.md`, `README Instructions.txt`
- `docs/KREDENSIAL_*.md`, `docs/evidence/`, `docs/UJI-ESP32.md`
- `*.pem`, `*.key`, `*.p12`, `*.jks`, `id_rsa*`, `credentials*.json`

Tindakan disarankan:

1. Rotasi password WiFi dan `DEVICE_SECRET` sebelum repo dibagikan.
2. Kosongkan `DEVICE_KEY_LEGACY` setelah semua firmware di-flash ulang.
3. Percent-encode password Supabase dengan karakter khusus (`: # ? @ %`).
4. Jangan gunakan `?pgbouncer=true`.

## 10. Catatan

- `POST /enroll` dan `POST /device/{id}/mode` menerima `X-Device-Id` tanpa key
  demi kompatibilitas firmware lama. Tutup setelah firmware baru.
- Koreksi absensi mencatat `updated_by` + `note`, belum before/after.
- SSE disimpan di memori (satu instance).
- Verifikasi laporan memakai tanggal WIB; server boleh berjalan di UTC.
