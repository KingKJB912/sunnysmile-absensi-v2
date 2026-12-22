# SunnySmile — Absensi RFID Klinik Gigi (Embedded System)

Sistem absensi RFID untuk klinik dokter gigi. Karyawan menempelkan kartu MIFARE ke
reader MFRC522 pada alat ESP32 yang sudah dirakit dalam kotak; alat mengirim
UID + timestamp ke server, server menentukan status kehadiran dan menampilkan
hasilnya di LCD.

**Stack final:** ESP32 + MFRC522 + LCD 16×2 → HTTP/HTTPS → **Go single binary**
(web admin + API + SSE) → **Supabase PostgreSQL**. Tanpa Next.js, Bun, Redis,
atau MQTT.

| Item | Nilai |
|---|---|
| Produksi | <https://sunnysmile-klinik.web.id> |
| Binary | Go ±14 MB, RAM ±22 MB saat live |
| Database | Supabase Transaction Pooler (6543) |
| Mata kuliah | CE631L Embedded System Design Lab, UMN |

---

## Struktur repo

```
sunnysmile-go_Embeded/     ← APLIKASI (Go): cmd, internal, web, migrations, deploy, docs
firmware/esp32-absensi/    ← firmware aktif (PlatformIO)
hardware/                  ← wiring, BOM, file KiCad (opsional)
T6-diagrams/               ← SVG diagram
docs/                      ← arsitektur ringkas
*.md (root)                ← dokumen tugas: PLAN, MIDTERM, DIAGRAMS, T6, HANDOFF
```

## Dokumentasi

Mulai dari **[sunnysmile-go_Embeded/docs/INDEX.md](sunnysmile-go_Embeded/docs/INDEX.md)**.

| Dokumen | Isi |
|---|---|
| [INDEX](sunnysmile-go_Embeded/docs/INDEX.md) | Peta dokumen, file penting, usecase |
| [ARSITEKTUR](sunnysmile-go_Embeded/docs/ARSITEKTUR.md) | Topologi & lapisan kode |
| [FITUR](sunnysmile-go_Embeded/docs/FITUR.md) | Semua fitur + cara pakai |
| [USECASE](sunnysmile-go_Embeded/docs/USECASE.md) | UC1–UC13 |
| [DIAGRAMS](sunnysmile-go_Embeded/docs/DIAGRAMS.md) | Mermaid: arsitektur, wiring, sequence, ERD |
| [HARDWARE-GUIDE](sunnysmile-go_Embeded/docs/HARDWARE-GUIDE.md) | Cara pakai alat dalam kotak |
| [TUTORIAL](sunnysmile-go_Embeded/docs/TUTORIAL.md) | Setup lokal dari nol |
| [HOSTING](sunnysmile-go_Embeded/docs/HOSTING.md) | VPS, Nginx, Certbot |
| [API](sunnysmile-go_Embeded/docs/API.md) | Endpoint & kontrak |
| [FIRMWARE](sunnysmile-go_Embeded/docs/FIRMWARE.md) | Build/flash ESP32 |
| [OPERASIONAL](sunnysmile-go_Embeded/docs/OPERASIONAL.md) | Runbook & keamanan |

## Quickstart

```powershell
cd sunnysmile-go_Embeded
Copy-Item .env.example .env      # isi DATABASE_URL Supabase + DEVICE_KEY + admin
go run ./cmd/server -seed-admin  # migrasi + admin pertama
go run ./cmd/server              # http://localhost:8080
```

Alat: isi `firmware/esp32-absensi/src/config.h` (WiFi, `DEVICE_SECRET`, `API_URL`),
lalu `pio run -t upload`.

## Fitur singkat

- Tap masuk/pulang otomatis, telat & pulang cepat dihitung server.
- Mode ENROLL: kartu baru muncul langsung di dashboard admin (SSE).
- Staf, kartu, absensi, jadwal, hari libur, rekap bulanan (ALPHA).
- Export CSV + Excel `.xlsx`, landing publik + kiosk.
- Keamanan: bcrypt 12, sesi cookie, cabut sesi, audit log, device key.


## Tim

Matthew Christian · Saviero Alim Pranoto · Kevin Jeremy Berutu · Frederick Djajalesmana
— Universitas Multimedia Nusantara, Teknik Komputer. Dosen: Dareen K. Halim.
