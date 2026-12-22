# Dokumentasi SunnySmile — Index

Sistem absensi RFID klinik gigi SunnySmile. **Satu binary Go** (backend + web admin + API
firmware + SSE), database **Supabase PostgreSQL**, alat **ESP32 + MFRC522 + LCD 16×2**
dalam kotak embedded.

Status produksi: **live** di <https://sunnysmile-klinik.web.id> sejak 19 Des 2026.

---

## 1. Mulai dari mana

| Kebutuhan | Dokumen |
|---|---|
| Gambaran sistem & topologi | [ARSITEKTUR.md](ARSITEKTUR.md) |
| Semua fitur + cara pakai di web | [FITUR.md](FITUR.md) |
| Daftar usecase (aktor + alur) | [USECASE.md](USECASE.md) |
| Cara pakai alat dalam kotak | [HARDWARE-GUIDE.md](HARDWARE-GUIDE.md) |
| Pasang dari nol (lokal) | [TUTORIAL.md](TUTORIAL.md) |
| Hosting / VPS / domain / TLS | [HOSTING.md](HOSTING.md) |
| Endpoint & kontrak API | [API.md](API.md) |
| Build & flash firmware | [FIRMWARE.md](FIRMWARE.md) |
| Runbook harian & keamanan | [OPERASIONAL.md](OPERASIONAL.md) |
| Diagram (mermaid + SVG) | [DIAGRAMS.md](DIAGRAMS.md) |
| Perintah CLI lengkap | [COMMANDS.md](COMMANDS.md) |
| WiFi & koneksi ESP32 | [WIFI-SETUP.md](WIFI-SETUP.md) |

Dokumen hardware (skematik, BOM) ada di repo root: `hardware/WIRING-ESP32.md`,
`hardware/BOM-SUNNSMILE.md`.

---

## 2. File penting

| File | Fungsi | Catatan |
|---|---|---|
| `cmd/server/main.go` | Entry point, flag, graceful shutdown | ⚠ inti aplikasi |
| `internal/service/attendance.go` | Aturan masuk/pulang/telat/cooldown | ⚠ logika bisnis |
| `internal/handler/scan.go` | Endpoint `/scan` firmware | ⚠ dipakai alat |
| `internal/handler/app.go` | Semua route | ⚠ peta URL |
| `internal/middleware/middleware.go` | Sesi admin, device key, CSRF/Origin | ⚠ keamanan |
| `migrations/*.sql` | Skema database (auto-migrate saat start) | ⚠ jangan diubah sembarangan |
| `web/templates/` + `web/static/` | UI admin (di-embed ke binary) | ⚠ ikut di-embed |
| `.env.example` | Template konfigurasi | ✅ boleh commit |
| `.env` | Konfigurasi asli + kredensial | ⛔ JANGAN commit |
| `deploy/` | systemd, Nginx, install, build | dipakai hosting |
| `firmware/esp32-absensi/src/config.h` | WiFi + device secret + URL | ⛔ JANGAN commit |
| `hardware/sunnysmile.kicad_*` | Rancangan PCB (opsional) | arsip |
| `docs/KREDENSIAL_*.md` | Kredensial admin/VPS | ⛔ JANGAN commit |
| `docs/evidence/`, `docs/UJI-ESP32.md` | Bukti uji (nama/UID asli) | ⛔ JANGAN commit |

---

## 3. Usecase → dokumen

| ID | Usecase | Dokumen utama |
|---|---|---|
| UC1 | Karyawan tap kartu masuk | HARDWARE-GUIDE §5, USECASE UC1 |
| UC2 | Karyawan tap kartu pulang | HARDWARE-GUIDE §5, USECASE UC2 |
| UC3 | Daftarkan kartu baru (ENROLL) | HARDWARE-GUIDE §6, FITUR §4 |
| UC4 | Admin login & kelola akun | FITUR §2, USECASE UC4 |
| UC5 | Kelola staf & kartu | FITUR §5, USECASE UC5 |
| UC6 | Koreksi / input absensi manual | FITUR §6, USECASE UC6 |
| UC7 | Atur jadwal & hari libur | FITUR §7, USECASE UC7 |
| UC8 | Rekap bulanan + export CSV/XLSX | FITUR §8, USECASE UC8 |
| UC9 | Kelola perangkat & mode alat | FITUR §9, USECASE UC9 |
| UC10 | Landing publik + kiosk | FITUR §3, USECASE UC10 |
| UC11 | Audit & keamanan akun | FITUR §10, USECASE UC11 |
| UC12 | Deploy & operasional VPS | HOSTING.md, OPERASIONAL.md |
| UC13 | Build & flash firmware | FIRMWARE.md |

---

## 4. Istilah

- **Tap** — menempelkan kartu MIFARE ke reader.
- **ENROLL** — mode alat untuk mengirim UID kartu baru ke dashboard (tidak mencatat absensi).
- **ALPHA** — jadwal kerja yang sudah lewat tetapi tidak ada catatan hadir/sakit/izin/cuti.
- **Cooldown** — jeda minimum antar-tap (default 60 detik) agar tidak dobel.
- **SSE** — Server-Sent Events; dashboard admin update tanpa refresh.
- **WIB** — zona waktu `Asia/Jakarta`; server boleh UTC, tanggal dihitung WIB.
