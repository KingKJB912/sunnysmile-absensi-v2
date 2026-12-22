# SunSmile — Sistem Absensi Klinik Dokter Gigi

**Mata Kuliah:** CE631L Embedded System Design Lab (Ganjil 2026/2027)
**Universitas:** Universitas Multimedia Nusantara — Teknik Komputer
**Dosen:** Dareen K. Halim
**Tim:** Matthew Christian, Saviero Alim Pranoto, Kevin Jeremy Berutu, Frederick Djajalesmana

---

## 1. Deskripsi Sistem

Sistem absensi RFID untuk klinik dokter gigi **SunnySmile**. Karyawan menempelkan
kartu MIFARE 1K ke reader MFRC522 yang terhubung ke ESP32-WROOM-32. ESP32 membaca
UID, mengirim timestamp WIB ke server, dan server menentukan status kehadiran
(`hadir` / `sakit` / `izin` / `cuti`) serta modifier terlambat / pulang cepat.
Hasil ditampilkan di LCD 16×2 dan dashboard admin.

Alat sudah dirakit dalam **kotak embedded** dengan adaptor 5V (lihat
`sunnysmile-go_Embeded/docs/HARDWARE-GUIDE.md`).

**Batasan domain:** klinik hanya punya **1 ruang**, jadi tidak ada fitur manajemen ruangan.

---

## 2. Tech Stack (Final)

| Lapisan | Teknologi | Alasan |
|---|---|---|
| Firmware | PlatformIO + Arduino Core, MFRC522, LiquidCrystal_I2C, ArduinoJson, LittleFS | standar lab, library matang |
| Transport | HTTP/HTTPS langsung dari ESP32 | payload kecil, tanpa broker, ramah firewall |
| Backend | **Go stdlib** + pgx/v5 + bcrypt, satu binary | RAM kecil, deploy = 1 file, template & aset di-embed |
| Realtime | **SSE** (`/api/events`) | cukup satu arah, sederhana di reverse proxy |
| Database | Supabase PostgreSQL (pooler 6543) | relasional, backup otomatis, tanpa Postgres lokal |
| Hosting | VPS Ubuntu + Nginx + Certbot | TLS otomatis, hemat resource |
| UI | `html/template` + CSS/JS vanilla (embedded) | tanpa build frontend |

**Tidak dipakai:** Next.js, Bun, Hono, Redis, MQTT/EMQX, Docker Compose.

### Tooling
- VS Code: Go, PlatformIO IDE, Mermaid, Draw.io, SQLTools
- CLI: Go 1.26+, git, PlatformIO Core
- Diagram: Mermaid (software) + KiCad/Draw.io (hardware)

---

## 3. Struktur Folder

```
D:\Sunnysmile_Embeded_Project\
├── sunnysmile-go_Embeded/          ← aplikasi Go + docs + deploy
│   ├── cmd/server/                 ← entry point
│   ├── internal/                   ← handler, service, repo, sse, middleware
│   ├── web/                        ← template + CSS + JS (embed)
│   ├── migrations/                 ← skema SQL (auto-migrate)
│   ├── deploy/                     ← systemd, Nginx, install, build
│   └── docs/                       ← dokumentasi lengkap (INDEX.md)
├── firmware/esp32-absensi/         ← firmware aktif
├── firmware/src/                   ← modul S1–S8 lama (arsip)
├── hardware/                       ← wiring, BOM, KiCad (opsional)
├── T6-diagrams/                    ← SVG diagram
├── docs/ARSITEKTUR.md              ← ringkasan arsitektur
├── PLAN-sunnysmile.md              ← dokumen ini
├── MIDTERM-SunSmile.md             ← jawaban midterm
├── DIAGRAMS-SunSmile.md            ← diagram tugas
└── T6-Skrip-Presentasi.md          ← skrip presentasi
```

---

## 4. Kontrak Data (Inti)

### 4.1 Status resmi

`hadir | sakit | izin | cuti` — terlambat & pulang cepat adalah modifier menit.

| Keadaan | status | late_minutes | early_minutes |
|---|---|---|---|
| Scan masuk ≤ jam masuk + toleransi | `hadir` | 0 | 0 |
| Scan masuk > batas toleransi | `hadir` | selisih | 0 |
| Scan pulang ≥ jam pulang | `hadir` | (tetap) | 0 |
| Scan pulang < jam pulang | `hadir` | (tetap) | selisih |
| Izin/sakit/cuti (admin) | sesuai | 0 | 0 |
| Tidak terjadwal / hari libur | `libur` | 0 | 0 |
| Terjadwal tapi tidak ada catatan | `ALPHA` (rekap) | 0 | 0 |

### 4.2 Konfigurasi klinik (ubah di `/admin/settings`)

```
jam_masuk        = "07:30"
toleransi_menit  = 30          → batas 08:00
jam_pulang       = "17:00"
cooldown_seconds = 60
```

### 4.3 Endpoint utama

```
POST /scan                    { uid, arah, waktu, device_id } → { nama, status, line1, line2, ... }
POST /enroll                  { uid, device_id } → kartu pending (mode ENROLL)
GET  /device/{id}/mode        mode + arah alat
GET  /healthz                 health check
GET  /admin/report?month=YYYY-MM   rekap + CSV/XLSX
```

Detail: `sunnysmile-go_Embeded/docs/API.md`.

---

## 5. Hardware (rakitan aktual dalam kotak)

| ID | Komponen | Spesifikasi | Usecase |
|---|---|---|---|
| H1 | ESP32 DOIT DevKit V1 (30-pin) | WiFi 2.4 GHz, 3.3V | Otak: RFID + LCD + HTTP |
| H2 | MFRC522 + MIFARE 1K | 13.56 MHz SPI, 3.3V | Baca UID kartu |
| H3 | LCD 16×2 I2C | alamat 0x27, 5V | Status & nama |
| H4 | Push button D13 | `INPUT_PULLUP` | Mode ABSEN/ENROLL + arah pulang |
| H5 | Adaptor 5V | — | Power alat |

Modul OLED/buzzer/LED/SPDT dari rancangan PCB lama **tidak dipasang** pada
firmware aktif (`HAS_BUZZER_LED 0`). Rancangan PCB tetap tersimpan sebagai arsip
(`hardware/BOM-SUNNSMILE.md`).

## 6. Software / Firmware (aktual)

| Modul | Implementasi |
|---|---|
| Init & pin | `setup()` — I2C, SPI, LittleFS, tombol |
| RFID | MFRC522 polling |
| Display | LCD 16×2 I2C (`showLcd`) |
| Tombol | debounce + short/long press (`checkModeButton`) |
| WiFi | `WiFi.h`, 2.4 GHz |
| Waktu | NTP + fallback header `Date` server |
| API | `HTTPClient`/`WiFiClientSecure` + ArduinoJson |
| Antrian offline | `LittleFS /queue.txt` |
| Mode | polling `/device/{id}/mode` tiap 1 s |

## 7. Backend & Database

| Tabel | Isi |
|---|---|
| `staff` | karyawan + UID kartu + soft delete |
| `attendance_logs` | absensi harian + telat/cepat + source |
| `work_schedules` | jadwal per tanggal |
| `holidays` | hari libur |
| `clinic_settings` | jam kerja + identitas klinik + landing |
| `devices` | mode, arah, last_seen |
| `admins`, `sessions`, `audit_logs` | akun, sesi, jejak aksi |

## 8. Usecase

| ID | Aktor | Usecase |
|---|---|---|
| UC1 | Karyawan | Tap absen masuk |
| UC2 | Karyawan | Tap absen pulang |
| UC3 | Admin | Registrasi kartu (ENROLL) |
| UC4 | Admin | Login & kelola akun |
| UC5 | Admin | Kelola staf & kartu |
| UC6 | Admin | Koreksi / input absensi |
| UC7 | Admin | Jadwal & hari libur |
| UC8 | Admin | Rekap + export |
| UC9 | Admin | Perangkat & mode alat |
| UC10 | Publik | Landing / kiosk |
| UC11 | Admin | Audit & keamanan |
| UC12 | Operator | Deploy & operasional |
| UC13 | Teknisi | Build & flash firmware |

Detail: `sunnysmile-go_Embeded/docs/USECASE.md`.

---

## 9. Status Eksekusi

### Fase A — Database
- [x] Skema Supabase (`migrations/001–005`, auto-migrate)
- [x] Seed admin via `-seed-admin`

### Fase B — Backend Go
- [x] Web admin + API + SSE dalam satu binary
- [x] Logika absensi server-side
- [x] CSV + XLSX, audit, sesi

### Fase C — Frontend (embedded di binary)
- [x] Landing publik + kiosk
- [x] Dashboard sidebar, staf, absensi, kartu, jadwal, rekap

### Fase D — Firmware ESP32
- [x] MFRC522 + LCD 16×2 + tombol D13
- [x] Offline queue, mode ENROLL, arah pulang
- [x] Uji end-to-end dengan alat fisik

### Fase E — Midterm
- [x] `MIDTERM-SunSmile.md` + `DIAGRAMS-SunSmile.md`

### Fase F — Hosting
- [x] Deploy VPS + Nginx + Certbot (`sunnysmile-klinik.web.id`)
- [x] Keepalive Supabase, audit produksi

---

## 10. Setup `.env` (lokal)

Di `sunnysmile-go_Embeded/.env`:

```ini
DATABASE_URL=postgresql://postgres.<ref>:<password>@...pooler.supabase.com:6543/postgres?sslmode=require
PORT=8080
SESSION_TTL_HOURS=8
DEVICE_KEY=<key-panjang>
DEVICE_KEY_LEGACY=<secret-firmware-lama>
ADMIN_USERNAME=admin
ADMIN_PASSWORD=<minimal-12-karakter>
```

**Keamanan:** `.env`, `config.h`, dan file kredensial wajib gitignored.

---

## 11. Anggaran Size

| Komponen | Estimasi |
|---|---|
| Folder aplikasi Go (source + docs + deploy) | ±5 MB |
| Binary Go | ±14 MB |
| Firmware (source) | < 1 MB |
| `firmware/.pio/` (build cache, tidak di-commit) | ±100 MB |
| **Repo bersih (tanpa build/cache/arsip)** | **< 10 MB** |

---

## 12. Referensi

1. `CE631L-Embedded System Design Lab-MidTerm-2627 (2).pdf` — soal midterm
2. `Software design principle of ESD Project (2).pdf` — rancangan awal
3. `SunSmile_Draf_Tabel_Komponen_Usecase.pdf` — komponen & usecase
4. `sunnysmile-go_Embeded/docs/INDEX.md` — dokumentasi sistem final
5. `hardware/WIRING-ESP32.md` — wiring aktual
6. `SunSmile_supabase_schema_original.sql` — skema awal (arsip)
