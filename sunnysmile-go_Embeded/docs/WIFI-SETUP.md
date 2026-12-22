# Panduan WiFi & Koneksi ESP32

## Arsitektur

```
Kartu RFID → RC522 (SPI) → ESP32 → WiFi → server /scan → Supabase
```

- **Arduino hanya power 5V** untuk LCD/board; tidak mengendalikan data.
- LCD 16×2 I2C (0x27) tetap dikendalikan **ESP32** (SDA/SCL ke ESP32).
- USB laptop hanya untuk flash, Serial Monitor, dan power saat testing.
- Server **tidak** membaca COM/USB. Absensi terjadi lewat HTTP dari ESP32.

## File konfigurasi

Edit:

```
firmware/esp32-absensi/src/config.h
```

Field penting:

```c
#define WIFI_SSID "NAMA_WIFI"
#define WIFI_PASS "PASSWORD_WIFI"
#define DEVICE_ID "pintu-utama"
#define DEVICE_SECRET "SAMAKAN_DENGAN_DEVICE_KEY"
#define API_URL "http://IP_SERVER:8080/scan"
```

`DEVICE_SECRET` harus sama dengan `DEVICE_KEY` di `.env` server, atau
`DEVICE_KEY_LEGACY` jika firmware lama.

## A. Laptop Anda (sekarang)

1. Nyalakan **Mobile Hotspot Windows**:
   - Settings → Network & Internet → Mobile hotspot → On
   - Band: **2.4 GHz** (ESP32 tidak mendukung 5 GHz)
   - SSID/password harus sama dengan `config.h`
2. Cari IP gateway hotspot:

   ```powershell
   ipconfig
   ```

   Biasanya `192.168.137.1`. IP ESP32 akan muncul sebagai `192.168.137.x`.
3. Jalankan server:

   ```powershell
   cd D:\Sunnysmile_Embeded_Project\sunnysmile-go_Embeded
   $env:PORT="8080"
   go run ./cmd/server
   ```

   Atau binary `sunnysmile.exe` dengan `PORT=8080`.
4. Izinkan port 8080 (PowerShell **Administrator**):

   ```powershell
   New-NetFirewallRule -DisplayName "SunnySmile 8080" `
     -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow
   ```

5. Set `API_URL`:

   ```c
   #define API_URL "http://192.168.137.1:8080/scan"
   ```

6. Flash:

   ```powershell
   cd firmware\esp32-absensi
   pio run -t upload
   pio device monitor -b 115200
   ```

7. Cek serial:

   ```
   [wifi] Connected, IP: 192.168.137.xxx
   [api] GET http://192.168.137.1:8080/health -> 200
   [jam] siap
   [mode] remote -> enroll   (jika di-set dari admin)
   ```

## B. Laptop teman

1. Di laptop teman, cari IP LAN/hotspot:

   ```powershell
   ipconfig
   ```

   Catat IPv4 adapter yang dipakai ESP32 (mis. `192.168.137.1` atau `192.168.1.10`).
2. Pastikan server listen di semua interface:

   ```powershell
   $env:PORT="8080"
   go run ./cmd/server
   ```
3. Izinkan port 8080 di firewall laptop teman.
4. Di `config.h` teman, ubah:
   - `WIFI_SSID` / `WIFI_PASS` ke hotspot teman,
   - `API_URL` ke `http://IP_LAPTOP_TEMAN:8080/scan`,
   - `DEVICE_SECRET` sama dengan `DEVICE_KEY` server teman.
5. Flash ulang, cek serial.
6. Jangan memakai IP `192.168.137.1` jika laptop teman memakai subnet lain.

## C. VPS (produksi nanti)

1. ESP32 pindah ke **WiFi klinik/router** (bukan hotspot laptop).
2. Power pakai **adapter 5V**; laptop tidak perlu nyala.
3. `config.h`:

   ```c
   #define WIFI_SSID "WIFI_KLINIK"
   #define WIFI_PASS "PASSWORD_KLINIK"
   #define API_URL "https://sunnysmile-klinik.web.id/scan"
   #define DEVICE_SECRET "KEY_PRODUKSI_BARU"
   ```

4. Flash ulang.
5. Pastikan WiFi klinik punya internet dan tidak memblokir HTTPS 443.
6. Server VPS tidak perlu membuka port ke ESP32; ESP32 yang outbound.
7. NTP: `pool.ntp.org`; jika diblokir, firmware memakai header `Date` dari server.

## Verifikasi cepat

Dari laptop:

```powershell
curl.exe http://127.0.0.1:8080/healthz
```

Dari ESP32 (Serial Monitor), cari:

```
[wifi] Connected
[api] GET .../health -> 200
[jam] siap
```

Tap kartu, lalu cek:

```
[http] code=200 ...
```

## Tombol D13 — mode & arah pulang

Firmware yang baru memakai satu tombol:

- **Short press** (< 600 ms): ganti mode `ABSEN` ↔ `ENROLL`.
- **Long press** (≥ 1,2 detik) saat `ABSEN`: ganti arah `MASUK` ↔ `PULANG`.
  - LCD: `ABSEN | PULANG` atau `ABSEN | MASUK`.
  - Serial: `[btn] Arah -> pulang`.
  - Setelah tap sukses, arah otomatis kembali ke `MASUK` (one-shot).
- Long press saat `ENROLL` diabaikan.
- Backend sudah menerima `arah: "pulang"`; tidak perlu ubah server.

Contoh uji pulang:

1. Tap pertama → masuk.
2. Tahan D13 ±1,5 detik sampai LCD `ABSEN | PULANG`.
3. Tap kartu → server mengisi `check_out`, LCD `Pulang OK`.
4. Arah kembali ke `MASUK`.

## Troubleshooting

| Gejala | Penyebab / solusi |
|---|---|
| `[wifi] Offline` | Hotspot mati, SSID/password salah, atau band 5 GHz. Pakai 2.4 GHz. |
| `[api] GET ... -1` | IP/port salah, server mati, firewall, atau ESP tidak satu jaringan. |
| `HTTP 401` | `DEVICE_SECRET` tidak sama dengan `DEVICE_KEY`/legacy. |
| `HTTP 404` | UID belum terdaftar; daftarkan lewat admin (mode ENROLL). |
| LCD mati | Arduino power 5V mati, atau kabel I2C LCD lepas. Arduino bukan pengendali data. |
| Jam 1970 | NTP gagal; tunggu sinkron header `Date`, atau cek internet. |
| Tap ditolak “NTP blm sinkron” | Firmware menolak tap sampai jam benar. |
| `COM3` tidak ada | Cek kabel USB data, driver CP210x, atau port dipakai Serial Monitor lain. |

## Catatan keamanan

- Jangan menaruh password WiFi di repo/README ini.
- `config.h` berisi kredensial; sudah gitignored.
- Ganti `DEVICE_SECRET` saat produksi dan hapus `DEVICE_KEY_LEGACY` dari server.
- HTTPS memakai `setInsecure()` di firmware; untuk produksi keras bisa pin CA cert nanti.
