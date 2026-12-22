# Wiring Aktual — ESP32 DevKit 30-pin

> Alat sudah dirakit dalam **kotak embedded** dengan adaptor 5V. Panduan pemakaian
> alat: `sunnysmile-go_Embeded/docs/HARDWARE-GUIDE.md`.
> BOM/PCB lama (OLED, 38-pin, RST GPIO27) **tidak** dipakai — lihat §9.

Tanggal verifikasi: **2026-12-19**  
Status serial terakhir:

```
[i2c] found: 0x27
[lcd] ok, alamat 0x27
[rfid] MFRC522 Firmware Version: 0x92
```

Ini adalah wiring yang **cocok dengan firmware** `firmware/esp32-absensi`.
Jangan memakai BOM/PCB lama sebagai acuan (PCB memakai OLED, RST GPIO27, tombol GPIO4).

## Tabel pin

| Komponen | Pin komponen | Pin ESP32 30-pin | GPIO | Keterangan |
|---|---|---|---|---|
| LCD 16×2 I2C | SDA | D21 | 21 | data I2C |
| LCD 16×2 I2C | SCL | D22 | 22 | clock I2C |
| LCD 16×2 I2C | VCC | 5V Arduino | — | backlight 5V |
| LCD 16×2 I2C | GND | GND common | — | **wajib** satu GND |
| MFRC522 | SDA/SS | D5 | 5 | chip select |
| MFRC522 | RST | D2 | 2 | reset |
| MFRC522 | SCK | D18 | 18 | SPI clock |
| MFRC522 | MOSI | D23 | 23 | SPI MOSI |
| MFRC522 | MISO | D19 | 19 | SPI MISO |
| MFRC522 | VCC | 3V3 | — | **3.3V, jangan 5V** |
| MFRC522 | GND | GND common | — | **wajib** satu GND |
| Push button | kaki 1 | D13 | 13 | ke GND |
| Push button | kaki 2 | GND | — | internal pull-up |
| Arduino | 5V | LCD VCC | — | **power saja** |
| Arduino | GND | GND common | — | **wajib** |
| Buzzer | — | D15 | 15 | nonaktif (`HAS_BUZZER_LED 0`) |
| LED hijau | — | D12 | 12 | nonaktif |
| LED merah | — | D14 | 14 | nonaktif |

## Aturan wiring

1. **Satu GND common** untuk ESP32, Arduino, LCD, MFRC522.
2. Arduino **hanya power** LCD 5V; tidak ada SDA/SCL ke Arduino.
3. ESP32 boleh dari USB/5V VIN; RC522 tetap 3.3V.
4. LCD backpack sering punya pull-up I2C ke 5V. ESP32 tidak 5V-tolerant; gunakan level shifter atau LCD 3.3V bila perlu.
5. Tombol D13 → GND, `INPUT_PULLUP`; tidak perlu resistor eksternal.
6. LCD alamat `0x27`; jika `0x3F`, firmware tetap mendeteksi.
7. Kontras VR1 di backpack LCD diatur setelah I2C terdeteksi.

## Cara verifikasi

1. Reset ESP32.
2. Serial harus menampilkan:
   ```
   [i2c] found: 0x27
   [lcd] ok, alamat 0x27
   [rfid] MFRC522 Firmware Version: 0x92
   ```
3. Jika `[i2c] found: (tidak ada)`:
   - cek GND common,
   - SDA D21, SCL D22,
   - VCC LCD 5V.
4. Jika `[rfid] 0x00`:
   - cek VCC 3.3V, GND, SS D5, RST D2, SCK D18, MOSI D23, MISO D19.
5. Jika I2C OK tetapi LCD kosong: putar VR1 kontras.

## Catatan mismatch PCB/BOM

| Item | BOM/PCB lama | Firmware aktual |
|---|---|---|
| Display | OLED SSD1306 0x3C | LCD 16×2 0x27 |
| RC522 RST | GPIO27 | **GPIO2** |
| Tombol mode | GPIO4 | **GPIO13** |
| LED hijau | GPIO2 | GPIO12 |
| Power | AMS1117 | Arduino 5V / USB |

PCB/BOM harus diperbarui jika ingin dibuat board produksi.

## 8. Instalasi dalam kotak

1. Power: adaptor **5V** → ESP32 (VIN/USB) dan LCD VCC. MFRC522 tetap **3V3 dari ESP32**.
2. GND: satu titik common untuk ESP32, MFRC522, LCD, dan tombol.
3. Panel: LCD menghadap luar, reader MFRC522 di permukaan (tanpa logam di depan antena),
   tombol D13 dapat dijangkau dari luar.
4. Kabel I2C/SPI sependek mungkin; jangan melipat di dekat antena RFID.
5. USB ESP32 tetap bisa diakses saat kotak dibuka (untuk flash ulang).
6. Beri ventilasi; hindari area basah.
7. Sebelum menutup: uji boot → LCD `0x27` → RFID `0x92` → WiFi → tap kartu.
