# Firmware ESP32 — Build, Flash, Konfigurasi

Status: alat produksi memakai `https://sunnysmile-klinik.web.id/scan`.
Usecase: UC1, UC2, UC3, UC13.

## 1. Lokasi & isi

```
firmware/esp32-absensi/     ← dipakai (aktif)
  platformio.ini
  src/main.cpp              ← logika alat
  src/config.h              ← WiFi, secret, URL (⛔ gitignored)
firmware/src/               ← modul S1–S8 lama (arsip, tidak dipakai)
```

Library: `MFRC522`, `LiquidCrystal_I2C`, `ArduinoJson`, `LittleFS`.
Target board: `esp32doit-devkit-v1`.

## 2. `config.h`

```c
#define WIFI_SSID "NAMA_WIFI_2G"
#define WIFI_PASS "PASSWORD_WIFI"
#define DEVICE_ID "pintu-utama"
#define DEVICE_SECRET "SAMAKAN_DENGAN_DEVICE_KEY"

#define API_URL "https://sunnysmile-klinik.web.id/scan"
#define NTP_SERVER "pool.ntp.org"
#define GMT_OFFSET_SEC (7 * 3600)

#define RC522_SS 5
#define RC522_RST 2
#define BTN_MODE_PIN 13
#define LCD_ADDR 0x27
#define LCD_COLS 16
#define LCD_ROWS 2
#define HAS_BUZZER_LED 0
```

- `DEVICE_SECRET` harus sama dengan `DEVICE_KEY` server (atau `DEVICE_KEY_LEGACY`).
- Ganti `API_URL` ke `http://IP_LAPTOP:8080/scan` untuk uji lokal.
- `MQTT_ENABLED 0` — MQTT tidak dipakai di produksi.

## 3. Build & flash

```powershell
cd firmware\esp32-absensi
pio run                       # compile
pio run -t upload             # flash (COM otomatis)
pio device monitor -b 115200  # serial
```

Tanpa `pio` di PATH:

```powershell
& "$env:USERPROFILE\.platformio\penv\Scripts\pio.exe" run -d "D:\Sunnysmile_Embeded_Project\firmware\esp32-absensi" -t upload
```

## 4. Log serial yang sehat

```
=== SunnySmile ESP32 Absensi ===
[i2c] found: 0x27
[lcd] ok, alamat 0x27
[rfid] MFRC522 Firmware Version: 0x92
[wifi] Connected, IP: 192.168.1.50
[api] GET https://.../health -> 200
[jam] siap
[absensi] Siap! mode=absen
```

## 5. Perilaku yang perlu diketahui

- **Jam:** NTP 3 detik; jika gagal, disinkron dari header `Date` server.
  Tap ditolak sampai jam benar (mencegah baris 1970).
- **Offline:** payload masuk `LittleFS /queue.txt`; dikirim ulang saat online.
  4xx saat flush dibuang agar antrian tidak macet.
- **Mode:** polling `GET /device/{id}/mode` tiap 1 detik → mengikuti dashboard.
- **Arah pulang:** one-shot; setelah tap sukses kembali `masuk`.
- **Cooldown:** diatur server (default 60 s), bukan firmware.
- **TLS:** `setInsecure()` (tanpa pin CA). Rencana pengerasan: pin CA cert.

## 6. Update firmware

1. Ubah `config.h` (URL/secret/WiFi) bila perlu.
2. `pio run -t upload`.
3. Cek serial + LCD.
4. Uji tap → cek dashboard.
5. Setelah semua alat pindah key baru: kosongkan `DEVICE_KEY_LEGACY` di server.

## 7. Troubleshooting

| Log | Arti | Solusi |
|---|---|---|
| `[i2c] found: (tidak ada)` | LCD tidak terdeteksi | cek GND/VCC, SDA=21, SCL=22, kontras |
| `[rfid] ... 0x00` | Reader tidak merespons | cek 3.3V, SS=5, RST=2, SCK/MOSI/MISO |
| `[api] GET ... -1` | Server tak terjangkau | IP/port, firewall, jaringan |
| `HTTP 401` | secret salah | samakan dengan `DEVICE_KEY` |
| `[jam] BELUM sinkron` | NTP/internet | cek koneksi; tunggu header Date |
| `COM3` tidak ada | Driver/kabel | driver CP210x, kabel USB data |

## 8. Catatan arsip

`firmware/src/*.h` (S1–S8) adalah modul desain kuliah (OLED, buzzer, saklar SPDT)
yang **tidak** dipakai firmware aktual. Jangan flash folder root `firmware/`;
selalu `firmware/esp32-absensi/`.
