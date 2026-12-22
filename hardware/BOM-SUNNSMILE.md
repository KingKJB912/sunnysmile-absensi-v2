# BOM-SUNNSMILE — H1–H10 → KiCad

> **Status: OPSIONAL / ARSIP.** Ini BOM **rancangan PCB** (38-pin, OLED, SPDT,
> buzzer, AMS1117). **Rakitan aktual dalam kotak** memakai: ESP32 DOIT DevKit V1
> 30-pin, MFRC522, **LCD 16×2 I2C 0x27**, **push button D13**, adaptor 5V —
> tanpa OLED/buzzer/LED/SPDT. Wiring aktual: `hardware/WIRING-ESP32.md`.
> BOM di bawah hanya relevan jika ingin membuat board produksi.

Sumber: `PLAN-sunnysmile.md §5`, `hal_pins.h`, `platformio.ini`, `DIAGRAMS-SunSmile.md §4`.
Keputusan: socket DevKit **38-pin**, power 5V→VIN + AMS1117 terpisah, 1 sheet datar.

## Tabel utama

| ID | Ref | Komponen | Nilai | Symbol KiCad | Footprint KiCad | Net koneksi |
|---|---|---|---|---|---|---|
| H7 | J1 | Jack DC barrel 5V/2A | 5V IN | `Connector:BarrelJack` | `BarrelJack_CUI_PJ-063AH_Horizontal` | +5V, GND |
| H7 | U1 | Regulator LDO | AMS1117-3.3 | `Regulator_Linear:AMS1117-3.3` | `SOT-223-3_TabPin2` | IN +5V, OUT +3V3, GND |
| H8 | C1 | Elko bulk | 470uF/10V | `Device:CP` | `CP_Radial_D8.0mm_P3.50mm` | +5V–GND (input U1) |
| H8 | C2 | Elko input | 10uF/16V | `Device:C_Polarized` | `CP_Radial_D5.0mm_P2.00mm` | +5V–GND |
| H8 | C3 | Keramik output | 100nF/50V | `Device:C` | `C_Disc_D3.0mm_P2.50mm` | +3V3–GND |
| H8+ | C4 | Elko output | 10uF/16V | `Device:C_Polarized` | `CP_Radial_D5.0mm_P2.00mm` | +3V3–GND (syarat stabilitas AMS1117) |
| H1 | U2 | ESP32 DevKit V1 38-pin | ESP32-WROOM-32 | `sunnysmile_lib:ESP32_DevKit_38` (custom) | `PinSocket_2x19_P2.54mm_Vertical` | lihat §Pin U2 |
| H9 | SW1 | Push button reset | — | `Switch:SW_Push` | `SW_PUSH_6mm` | EN–GND |
| H9 | R1 | Pull-up EN | 10k | `Device:R` | `R_Axial_DIN0207_L6.3mm_D2.5mm_P7.62mm` | EN–+3V3 |
| H2 | J2 | Modul MFRC522 | 13.56MHz SPI | `sunnysmile_lib:MFRC522_Module` (custom) | `PinHeader_1x08_P2.54mm_Vertical` | +3V3,RFID_RST,GND,IRQ(R7 NC),MISO,MOSI,SCK,RFID_SS |
| H3 | J3 | Modul OLED SSD1306 | 128×64 I2C 0x3C | `sunnysmile_lib:SSD1306_I2C` (custom) | `PinHeader_1x04_P2.54mm_Vertical` | GND,+3V3,SCL,SDA |
| H4 | SW2 | Saklar SPDT | — | `Switch:SW_SPDT` | `SW_SPDT_PCM12` | COM–GND, NO–MODE_SW |
| H4 | R3 | Pull-up mode | 10k | `Device:R` | axial (sama) | MODE_SW–+3V3 |
| H5 | BZ1 | Buzzer aktif | 5V 2.3kHz | `Device:Buzzer` | `Buzzer_12x9.5RM7.6` | (+) +5V, (−) kolektor Q1 |
| H5 | Q1 | Transistor NPN | 2N2222 (pakai PN2222A) | `Transistor_BJT:PN2222A` | `TO-92_Inline` | B←R4, E→GND, C→BZ1(−) |
| H5 | R4 | Resistor basis | 1k | `Device:R` | axial (sama) | BUZZ_CTRL–basis Q1 |
| H6 | D4 | LED hijau | Vf 2V If 6mA | `Device:LED` | `LED_D5.0mm` | anoda←R5, katoda→GND |
| H6 | R5 | Pembatas hijau | 220R | `Device:R` | axial (sama) | LED_GREEN–anoda D4 |
| H6 | D5 | LED merah | Vf 2V If 6mA | `Device:LED` | `LED_D5.0mm` | anoda←R6, katoda→GND |
| H6 | R6 | Pembatas merah | 220R | `Device:R` | axial (sama) | LED_RED–anoda D5 |

Catatan: `Device:LED` = **pin 1 katoda, pin 2 anoda** (kebalikan dugaan umum). `Transistor_BJT:PN2222A` = TO-92 ekuivalen 2N2222, cocok dengan H5.

## Pin U2 — ESP32_DevKit_38 (38 = 2×19)

Nomor = nomor fisik header 1–38 (1–19 sisi kiri atas→bawah, 20–38 sisi kanan atas→bawah).
GPIO = label silkscreen board DOIT umum. **Verifikasi visual ke board fisik sebelum PCB.**

| Pin | GPIO | Net | Pin | GPIO | Net |
|---|---|---|---|---|---|
| 1 | EN | `EN` | 20 | 23 | `RFID_MOSI` |
| 2 | VP(36) | NC | 21 | 22 | `I2C_SCL` |
| 3 | VN(39) | NC | 22 | 21 | `I2C_SDA` |
| 4 | 34 | NC | 23 | 19 | `RFID_MISO` |
| 5 | 35 | NC | 24 | 18 | `RFID_SCK` |
| 6 | 32 | NC | 25 | 5 | `RFID_SS` |
| 7 | 33 | NC | 26 | 2 | `LED_GREEN` |
| 8 | 25 | NC | 27 | 4 | `MODE_SW` |
| 9 | 26 | NC | 28 | 15 | `BUZZ_CTRL` |
| 10 | 27 | `RFID_RST` | 29 | GND | `GND` |
| 11 | 14 | `LED_RED` | 30 | 13 | NC |
| 12 | 12 | NC | 31 | 3V3 | **JANGAN dipakai** |
| 13 | GND | `GND` | 32 | 16 | NC |
| 14 | 13 | NC | 33 | 17 | NC |
| 15–18 | cadangan/GND | NC | 34 | 1(TX0) | NC |
| 19 | VIN(5V) | `+5V` | 35–38 | 0/VP/GND/3V3 | NC kecuali GND |

NC = beri flag no-connect saat schematic; pin 31 (3V3) sengaja tidak dipakai.

## Symbol custom (`sunnysmile_lib.kicad_sym`, scope project)

1. **ESP32_DevKit_38** — 38 pin sesuai tabel di atas; tipe: power_in (EN,GND,VIN), bidirectional (GPIO), power_in (3V3-out pin 31). Footprint default: `PinSocket_2x19_P2.54mm_Vertical`.
2. **MFRC522_Module** — 8 pin (1:3V3, 2:RST, 3:GND, 4:IRQ, 5:MISO, 6:MOSI, 7:SCK, 8:SS); tipe: power_in (1,3), input (2,4,5,6,7,8). IRQ diberi NC karena firmware polling.
3. **SSD1306_I2C** — 4 pin (1:GND, 2:VCC, 3:SCL, 4:SDA); tipe: power_in (1,2), bidirectional (3,4). Modul tanpa pin RESET (driver pakai `-1`).

## LCSC/JLCPCB (diisi saat fab)

Kolom diisi via `/kicad-lib` + toolbox `jlcpcb` (`search_jlcpcb_parts`): AMS1117-3.3, PN2222A, buzzer 5V aktif, LED 5mm, SW_SPDT PCM12, push 6mm, elko/keramik, barrel jack, pin header/socket 2.54mm. DevKit, MFRC522, OLED = modul jadi (beli terpisah, tidak dirakit JLCPCB).
