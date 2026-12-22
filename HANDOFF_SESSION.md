# Handoff — Status Proyek SunnySmile

Terakhir diperbarui: 21 Des 2026. Dokumen ini catatan serah-terima, bukan rencana
migrasi. Stack final: **Go single binary + Supabase**, firmware ESP32, alat dalam kotak.

## 1. Yang sudah selesai

- Aplikasi Go: web admin, landing, API firmware, SSE, CSV/XLSX, audit, sesi.
- Database Supabase (migrasi 001–005) + seed admin.
- Firmware: MFRC522, LCD 16×2 I2C, tombol D13 (mode + arah pulang), offline queue,
  mode ENROLL, polling mode dari server.
- Alat dirakit dalam kotak + adaptor 5V.
- Hosting produksi: `https://sunnysmile-klinik.web.id` (Nginx + Certbot, keepalive).
- Hapus staf = **hard delete** (konfirmasi ketik UID) + migration `006_staff_uid_reuse.sql`
  sehingga UID/kartu staf terhapus bisa dipakai ulang.
- Stack lama (Next.js/Bun/Hono/Redis/MQTT) **dihapus** dari repo.

## 2. Wiring aktual (dalam kotak)

| Komponen | Pin ESP32 |
|---|---|
| MFRC522 SS | D5 (5) |
| MFRC522 RST | D2 (2) |
| MFRC522 SCK/MOSI/MISO | D18 / D23 / D19 |
| MFRC522 VCC | 3V3 |
| LCD SDA / SCL | D21 / D22 |
| LCD VCC | 5V |
| Tombol mode | D13 → GND |

Satu GND common untuk semua. Detail: `hardware/WIRING-ESP32.md`.

## 3. Status firmware

- `API_URL` = `https://sunnysmile-klinik.web.id/scan`
- `DEVICE_SECRET` = `DEVICE_KEY` produksi (32 karakter)
- `MQTT_ENABLED 0`, `HAS_BUZZER_LED 0`
- LCD alamat `0x27` (fallback `0x3F`)
- Tampilan LCD memakai teks `API OK:3000` (bawaan firmware, kosmetik — server di 8080)

## 4. Jika perlu mengulang tes lokal

1. `cd sunnysmile-go_Embeded; go run ./cmd/server` (port 8080).
2. `config.h`: `API_URL "http://IP_LAPTOP:8080/scan"`, `DEVICE_SECRET` = `DEVICE_KEY`.
3. `pio run -t upload` lalu `pio device monitor -b 115200`.
4. Setelah selesai, kembalikan `API_URL` ke URL produksi dan flash ulang.
5. Hapus `/queue.txt` lama bila ada baris backdate (LittleFS).

## 5. Yang belum / opsional
- Pin CA certificate di firmware (sekarang `setInsecure()`).
- Tutup endpoint legacy `POST /enroll` & `POST /device/{id}/mode` (tanpa device key).
- Multi-admin/role UI (kolom `role` sudah ada).
- SSE multi-instance (sekarang memori, satu instance).
- Rancangan PCB produksi (file KiCad tersimpan; alat sekarang pakai DevKit + modul).

## 6. File yang tidak boleh di-commit

`.env`, `firmware/esp32-absensi/src/config.h`, `URI_Supabase.txt`,
`docs/KREDENSIAL_*.md`, `docs/evidence/`, `docs/UJI-ESP32.md`,
`debugging.md`, `README Instructions.txt`, `untuk projek password.txt`.

## 7. Dokumen acuan

- `sunnysmile-go_Embeded/docs/INDEX.md` — peta lengkap.
- `sunnysmile-go_Embeded/docs/HARDWARE-GUIDE.md` — cara pakai alat.
- `sunnysmile-go_Embeded/docs/OPERASIONAL.md` — runbook harian.
