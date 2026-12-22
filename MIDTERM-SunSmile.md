# CE631L Embedded System Design Lab — Mid Term Exam
## SunSmile: Sistem Absensi RFID Klinik Dokter Gigi

**Anggota tim:**
- Matthew Christian (00000111296)
- Saviero Alim Pranoto (00000130935)
- Kevin Jeremy Berutu (00000108771)
- Frederick Djajalesmana (00000116966)

**Mata Kuliah:** CE631L Embedded System Design Lab
**Semester:** Ganjil 2026/2027
**Dosen:** Dareen K. Halim

---

> **Catatan implementasi aktual (Des 2026).** Dokumen ini adalah jawaban desain
> midterm. Implementasi final memakai **Go single binary + Supabase** (bukan
> Next.js/Bun) dan hardware rakitan **LCD 16×2 I2C**, **push button D13**, dan
> **adaptor 5V** (bukan OLED/SPDT/buzzer). Perbedaan detail desain vs rakitan
> aktual tercatat di `PLAN-sunnysmile.md §5` dan
> `sunnysmile-go_Embeded/docs/HARDWARE-GUIDE.md`. Rancangan H1–H10 di bawah tetap
> dipertahankan sebagai keputusan desain awal.

---

## Soal 1 — Problem Identification & System as Solution (20%)

### 1a. Problem Statement (10 pts)

Klinik dokter gigi **SunSmile** masih mencatat kehadiran 5 asisten dokter secara manual
di atas kertas. Berdasarkan observasi langsung dan wawancara dengan pihak klinik,
kami mengidentifikasi beberapa masalah:

1. **Rentan kesalahan & kecurangan.** Pencatatan manual bisa diisi sendiri oleh
   asisten tanpa bukti fisik kehadiran. Tidak ada verifikasi independen bahwa
   orang yang tercatat benar-benar hadir di lokasi.
2. **Rekap lambat & rentan salah hitung.** Setiap akhir bulan, admin harus
   menghitung ulang hari hadir masing-masing asisten untuk payroll
   (`hari hadir × Rp 120.000`). Proses ini memakan waktu berjam-jam dan
   sering terjadi selisih hitung.
3. **Tidak ada visibilitas real-time.** Dokter (dr. Santoso) tidak tahu siapa
   yang sudah hadir pada hari tertentu sampai bertanya langsung atau mengecek
   buku manual. Jika ada asisten izin mendadak, dokter baru sadar saat klinik
   sudah buka.
4. **Pengelolaan izin tidak terstruktur.** Pengajuan izin dilakukan via chat
   WhatsApp, mudah hilang, dan status persetujuannya ambigu (sudah dibaca?
   disetujui? ditolak?).
5. **Kartu identitas terpisah dari sistem.** Setiap asisten punya kartu
   identitas fisik, tapi kartu tersebut tidak terhubung dengan database
   kehadiran apapun.

**Konteks domain:** Klinik SunSmile beroperasi di **satu ruang** dengan jam
operasional Senin–Sabtu. Jam masuk resmi 07:30, batas toleransi terlambat 08:00,
dan jam pulang 17:00.

### 1b. Solusi: Fungsi & Alur Sistem (10 pts)

**SunSmile** adalah sistem absensi berbasis RFID yang menggabungkan perangkat
keras embedded (ESP32) dengan backend cloud (Supabase) dan dashboard web yang
di-embed di dalam binary Go.

**Alur kerja utama (UC1 — Tap absen):**

```
Asisten tempel kartu MIFARE 1K
        ↓
ESP32 (MFRC522) baca UID 13.56MHz
        ↓
Cek NTP: apakah waktu sudah sinkron?
        ↓
HTTP POST /scan { uid, arah: "masuk", waktu: ISO 8601, device_id }
        ↓
Backend (Go single binary) terima request
        ↓
Cari UID di tabel employee → jika tidak ada, kirim error E3
        ↓
Cari baris schedule hari ini untuk UID
        ↓
Server hitung: late_minutes = max(0, scan_masuk − 08:00)
        ↓
Update schedule: status = "hadir", check_in, late_minutes
        ↓
Catat audit trail di scan_log
        ↓
Response ke ESP32: { nama, status, terlambat_menit }
        ↓
ESP32 tampilkan nama + jam di OLED SSD1306
        ↓
Buzzer beep 1x (OK) + LED hijau
        ↓
Dashboard admin update real-time (Go + SSE)
```

**Mengapa sistem ini membuktikan diri sebagai solusi:**

| Masalah | Solusi SunSmile |
|---|---|
| Kesalahan & kecurangan | Tap kartu fisik = bukti kehadiran di lokasi. UID unik per kartu, tidak bisa dipalsukan tanpa kartu fisik. |
| Rekap lambat & salah hitung | Server menghitung otomatis: `SUM(hari hadir) × wage`. Dashboard menampilkan estimasi gaji real-time. |
| Tidak ada visibilitas real-time | Dashboard web menampilkan status seluruh tim hari ini, update otomatis saat ada scan. |
| Izin tidak terstruktur | Fitur pengajuan izin di dashboard dengan status jelas: pending → approved/rejected. |
| Kartu tidak terhubung | Mode registrasi (saklar WRITE) menulis UID ke kartu dan mendaftarkannya ke database sekaligus. |

**Use case lain yang didukung:**
- **UC2 (Registrasi kartu):** admin pindah saklar ke mode WRITE → ESP32 tunggu
  kartu kosong → tulis UID → POST /employee → konfirmasi di OLED.
- **UC3 (Kelola karyawan):** admin CRUD karyawan via dashboard, termasuk
  revoke kartu (`card_exists = false`).
- **UC5 (Izin/cuti):** asisten ajukan izin via web → dokter approve/reject →
  schedule otomatis berubah jadi status `izin`.
- **UC6 (Rekap/payroll):** dashboard bulanan dengan view PostgreSQL
  `v_dashboard_monthly` yang menghitung `hari hadir × wage`.
- **UC7 (Waktu + error):** NTP sync otomatis, kode error E1–E5 di OLED.

---

## Soal 2 — Embedded System Design: Hardware-Software Co-Design (20%)

### Fungsi sistem dan pemisahan implementasi

Pemisahan hardware vs software didasarkan pada tiga pertimbangan teknis:
**(1) latensi, (2) kapabilitas resource ESP32, (3) kebutuhan konsistensi data.**

| Fungsi | Implementasi | Alasan teknis |
|---|---|---|
| Baca UID kartu RFID | **Hardware** (MFRC522 + SPI) | Proses fisik RF 13.56MHz butuh sirkuit analog. ESP32 hanya mengurus digital via SPI @10MHz. Jangkauan 0–5cm cocok untuk pintu masuk. |
| Tampilkan nama/jam/error | **Hardware** (OLED SSD1306 I2C) | Butuh antarmuka visual fisik di pintu. I2C @400kHz cukup untuk refresh 128×64. Konsumsi 20mA tidak membebani daya. |
| Feedback suara & cahaya | **Hardware** (buzzer + LED) | Respon instan (sub-100ms) tanpa menunggu network round-trip. Buzzer via transistor 2N2222 karena ESP32 GPIO 3.3V tidak bisa drive 30mA langsung. |
| Pilih mode absen/registrasi | **Hardware** (saklar SPDT) | Input fisik sengaja dipisah dari software agar tidak bisa di-ubah via UI. Admin fisik mengoperasikan mode registrasi. |
| Koneksi jaringan | **Software** (WiFi.h) | ESP32 punya radio WiFi bawaan (hardware), tapi stack TCP/IP & logika reconnect adalah software. |
| Sinkronisasi waktu | **Software** (NTP via UDP) | ESP32 tidak punya RTC akurat; butuh referensi eksternal. NTP adalah protokol software via UDP port 123. |
| Hitung terlambat/pulang cepat | **Software** (server, BUKAN ESP32) | **Keputusan desain paling penting.** Alasan: (a) jika dikunci di firmware, perubahan jam masuk butuh re-flash semua alat; (b) server punya timestamp NTP yang sama untuk semua perangkat → tidak ada drift; (c) logika `max(0, scan − 08:00)` sepele di server tapi boros ROM jika dikodekan di ESP32. |
| Tentukan status absen/libur | **Software** (server, saat query) | Status `absen` hanya bisa ditentukan setelah hari selesai (terjadwal + tanpa scan + tanpa izin). ESP32 tidak tahu jadwal orang lain, jadi tidak bisa menentukan ini sendiri. |
| Rekap bulanan + payroll | **Software** (PostgreSQL view) | Agregasi data 5 karyawan × 30 hari butuh query SQL. Mustahil dilakukan di ESP32 dengan 520KB SRAM. |
| Validasi UID terdaftar | **Software** (server) | Database 5+ karyawan tidak muat & cepat usang jika disimpan di ESP32. Server adalah single source of truth. |

### Threshold & batasan hardware

| Resource | Nilai | Implikasi desain |
|---|---|---|
| SRAM ESP32 | 520 KB | WiFi + HTTPClient + JSON parse makan ~60KB. UID disimpan sebagai `unsigned long long` (8 byte), bukan String, untuk hemat memori. |
| Flash | 4 MB | Firmware kami: 985KB (75.2%) dari 1.31MB partisi Arduino. Masih ada ruang untuk fitur tambahan. |
| GPIO voltage | 3.3V | Buzzer 5V butuh transistor 2N2222 sebagai switch level-shifter. MFRC522 & SSD1306 kompatibel 3.3V langsung. |
| SPI clock | 10 MHz max | MFRC522 stabil di bawah 10MHz. Kami pakai default SPI (biasanya ~8MHz). |
| I2C clock | 400 kHz | SSD1306 support fast-mode. Cukup untuk render teks 128×64. |
| WiFi Tx current | ~170mA spike | Brown-out risk! Sebabnya kami tambah cap 470µF (bulk) + 10µF + 100nF (decoupling) di rail 3.3V AMS1117. |
| MFRC522 range | 0–5 cm | Sengaja dipilih agar tidak ada false-read dari kartu di kantong orang yang lewat. |

---

## Soal 3 — Modular Hardware Design (20%)

### 3a. Daftar komponen (10 pts)

| ID | Komponen | Spesifikasi kunci | Usecase | Alasan pemilihan |
|---|---|---|---|---|
| H1 | ESP32-WROOM-32 DevKit | Xtensia LX6 240MHz, 520KB SRAM, 4MB Flash, WiFi b/g/n, 3.3V | Otak sistem: RFID + OLED + HTTP + FSM | WiFi bawaan menghilangkan modul network terpisah. Dua core (PROTOCOL + APP) cocok untuk FSM + network paralel. Dokumentasi Arduino core sangat matang. |
| H2 | MFRC522 + MIFARE 1K | 13.56MHz, SPI hingga 10MHz, 3.3V, range 0–5cm, UID 4/7-byte | Baca UID + tulis kartu baru | Frekuensi 13.56MHz lebih aman dari 125kHz (tidak bisa di-cloning dengan reader murah). MIFARE 1K industri standar untuk kartu absensi. |
| H3 | OLED SSD1306 0.96" | 128×64, I2C addr 0x3C, 400kHz, 20mA, 3.3V | Idle / nama+jam / error E1–E5 | I2C hanya butuh 2 pin (SDA/SCL) — hemat GPIO vs SPI display. Konsumsi 20mA sangat kecil. SSD1306 adalah display monokrom paling umum, library Adafruit stabil. |
| H4 | Saklar SPDT + R 10k pull-up | HIGH=READ, LOW=WRITE | Mode absen vs registrasi | Saklar fisik SPDT (bukan tombol) artinya mode ditentukan posisi fisik — tidak bisa berubah karena noise/bounce. R 10k pull-up pastikan logika deterministik. |
| H5 | Buzzer 5V + 2N2222 + R 1k | 2.3kHz, 30mA | Beep OK 1x / gagal 2x | Feedback audio dibutuhkan karena asisten mungkin tidak melihat OLED. 2N2222 sebagai switch karena GPIO 3.3V/12mA tidak cukup drive 30mA. R 1k limit base current. |
| H6 | LED hijau + merah + R 220Ω | Vf 2V, If 6mA | Hijau=hadir, merah=error | Indikator visual jarak jauh. R 220Ω: `(3.3V − 2V) / 6mA ≈ 220Ω` dari hukum Ohm. |
| H7 | Adaptor 5V/2A + AMS1117-3.3V | 3.3V max 1A | 5V untuk buzzer/OLED, 3.3V untuk ESP/RFID | AMS1117 dipilih karena dropout rendah & murah. 1A cukup: ESP32 (250mA peak) + MFRC522 (26mA) + OLED (20mA) ≈ 300mA. |
| H8 | Cap 470µF + 10µF + 100nF | Bulk + decoupling | Anti brownout saat WiFi Tx | WiFi transmit spike ~170µs @ 170mA. Tanpa bulk cap, AMS1117 bisa drop di bawah 3.0V → ESP32 brownout reset. 100nF untuk noise high-freq, 10µF untuk mid, 470µF untuk transien besar. |
| H9 | Button reset + R 10k | ke pin EN | Reset manual | Pin EN active-low; button ke GND + pull-up 10k. Standar ESP32. |
| H10 | Proto/PCB + kabel <20cm | — | Interkonek final | Kabel pendek mengurangi parasitic capacitance pada bus SPI/I2C 10–400kHz. |

### 3b. Skematik Hardware (10 pts)

Skematik lengkap dengan koneksi sinyal & power ada di:
**`schematic-sunnysmile.drawio`** (buka dengan extension Draw.io VS Code)

**Ringkasan koneksi sinyal:**

**ESP32 ↔ MFRC522 (SPI, hardware SPI):**
```
ESP32 GPIO5  (SS)   → MFRC522 SDA/SS
ESP32 GPIO22 (RST)  → MFRC522 RST
ESP32 GPIO23 (MOSI) → MFRC522 MOSI
ESP32 GPIO19 (MISO) ← MFRC522 MISO
ESP32 GPIO18 (SCK)  → MFRC522 SCK
ESP32 3.3V          → MFRC522 3.3V
ESP32 GND           → MFRC522 GND
```

**ESP32 ↔ SSD1306 OLED (I2C):**
```
ESP32 GPIO21 (SDA) ↔ OLED SDA
ESP32 GPIO22 (SCL) ↔ OLED SCL
```
> Catatan: GPIO22 dipakai bersama MFRC522 RST. Tidak ada konflik karena
> I2C open-drain & RST adalah output push-pull ke MFRC522 — keduanya tidak
> aktif simultan secara elektrik bermasalah. **Namun di revisi PCB berikutnya,
> kami rekomendasikan memindahkan RST MFRC522 ke GPIO13 untuk isolasi penuh.**

**ESP32 ↔ Saklar, Buzzer, LED:**
```
ESP32 GPIO4  ← SPDT switch (INPUT_PULLUP, R 10k eksternal)
                SPDT center → GND, ujung lain → 3.3V
ESP32 GPIO15 → R 1k → Base 2N2222 → Kolektor → Buzzer(−), Buzzer(+) → 5V
                Emitter 2N2222 → GND
ESP32 GPIO2  → R 220Ω → LED hijau anoda, katoda → GND
ESP32 GPIO14 → R 220Ω → LED merah anoda, katoda → GND
```

**Rail power:**
```
Adaptor 5V/2A ──┬── AMS1117-3.3V ──┬── C470µF ── GND
                │                   ├── C10µF  ── GND
                │                   └── C100nF ── GND
                │                   → ESP32 3.3V, MFRC522 3.3V, OLED VCC
                └──────────────────→ Buzzer(+), (via 2N2222)
                └──────────────────→ ESP32 VIN (5V tolerant)
GND (common) ───┴──────────────────────────────────────────
```

**Button reset:**
```
ESP32 EN ← R 10k pull-up → 3.3V
ESP32 EN ← Button → GND
```

**Skematik visual (Mermaid ASCII render):**

```
                    ┌─────────────────────────────────┐
                    │        ADAPTOR 5V/2A             │
                    └───────┬─────────────────┬───────┘
                            │                 │
                     ┌──────▼──────┐         │ (5V rail)
                     │  AMS1117    │         │
                     │  3.3V/1A    │         │
                     └──────┬──────┘         │
                            │ C470µF+10µF    │
                            │ +100nF → GND   │
                            │ (3.3V rail)    │
        ┌───────────────────┼─────────────────┼───────────────────┐
        │                   │                 │                   │
   ┌────▼────┐         ┌────▼────┐       ┌────▼────┐         ┌────▼────┐
   │ MFRC522 │         │  ESP32  │       │ OLED    │         │ Buzzer  │
   │ RFID    │◄─SPI───►│ WROOM-32│◄─I2C──►│SSD1306  │         │ 5V 2.3k │
   │ 3.3V    │  GPIO5  │ 3.3V    │ GPIO21│ 3.3V    │         │ (via    │
   │         │  19,18  │         │ GPIO22│         │         │ 2N2222) │
   │         │  23,22  │         │       │         │         └─────────┘
   └─────────┘         │         │       └─────────┘
                       │ GPIO4◄──┴── SPDT Switch (R10k pull-up)
                       │ GPIO15──────► R1k → 2N2222 Base
                       │ GPIO2 ──────► R220 → LED hijau
                       │ GPIO14 ─────► R220 → LED merah
                       │ EN ◄── R10k pull-up + Button → GND
                       └──────────────┘
```

---

## Soal 4 — Modular Software Design (20%)

### 4a. Daftar modul software (10 pts)

Firmware dipartisi menjadi 8 modul dengan prinsip **satu modul = satu tanggung jawab**.
Setiap modul expose API minimal via namespace, sehingga modul lain tidak perlu
tahu detail implementasi internal.

| ID | Modul | File | Library | Fungsi spesifik |
|---|---|---|---|---|
| S1 | `hal_pins` | `hal_pins.h` | Arduino.h | Definisi & inisialisasi semua pin GPIO. Konstanta pin terpusat di sini agar modul lain cukup refer `hal_pins::PIN_*`. Ini adalah satu-satunya tempat yang tahu nomor pin fisik. |
| S2 | `drv_rfid` | `drv_rfid.h` | SPI.h + MFRC522.h | Driver MFRC522. `poll()` cek kartu setiap 200ms (rate-limit), `bacaUid()` & `bacaUidBigint()` kembalikan UID, `tulisKartu()` untuk mode WRITE, `selesai()` halt kartu. |
| S3 | `drv_display` | `drv_display.h` | Wire.h + Adafruit_SSD1306 + Adafruit_GFX | Abstraksi layar: `tampilIdle()`, `tampilHadir()`, `tampilError(E1–E5)`, `tampilRegistrasi()`. Modul ini tidak tahu APA yang ditampilkan, hanya BAGAIMANA menampilkannya. |
| S4 | `drv_switch_buzz` | `drv_switch_buzz.h` | Arduino.h | Baca saklar dengan debounce 50ms (`isReadMode()`), kendalikan buzzer (`beepOk()` 1x, `beepGagal()` 2x) dan LED. |
| S5 | `net_wifi` | `net_wifi.h` | WiFi.h | Manajemen WiFi: `connect()` blocking dengan timeout, `loop()` reconnect non-blocking, `rssi()` untuk monitoring sinyal. |
| S6 | `net_time` | `net_time.h` | time.h + WiFiUDP | Sinkron NTP: `iso8601()` untuk timestamp server, `jam()` & `tanggal()` untuk OLED, `cekSinkron()` validasi (tahun ≥ 2026). |
| S7 | `net_api` | `net_api.h` | HTTPClient.h + ArduinoJson.h | Klien REST: `getEmployee(uid)`, `postScan(uid, arah, waktu, device)`, `cekHandshake()`, `postEmployee()`. Parse JSON response ke struct. |
| S8 | `app_fsm` | `app_fsm.h` | — | Finite State Machine non-blocking. Meng-orchestrate semua modul S1–S7. State: IDLE → SCAN → UPLOAD → HASIL, dan IDLE → WRITE_HANDSHAKE → WRITE_TULIS. |

**Modul backend (server, untuk kelengkapan):**

| ID | Modul | Fungsi |
|---|---|---|
| B1 | `internal/config` + `clinic_settings` | Konfigurasi klinik (jam masuk, toleransi, jam pulang, cooldown). Diubah tanpa re-flash firmware. |
| B2 | `internal/db` + `internal/repo` | Koneksi pgxpool (SimpleProtocol) + query PostgreSQL. |
| B3 | `internal/service/attendance.go` | Logika penilaian: masuk/pulang, telat, pulang cepat, cooldown, anti double-tap. |
| B4 | `internal/handler/scan.go` | Endpoint `POST /scan` + `POST /api/scan`. |
| B5 | `internal/handler/schedule.go` | Jadwal kerja & hari libur. |
| B6 | `internal/handler/admin.go` | CRUD staf + kartu + absensi. |
| B7 | `internal/handler/report.go` | Rekap bulanan + CSV + XLSX. |
| B8 | `internal/handler/app.go` | Route, dashboard, SSE, settings, security. |

### 4b. Diagram software (10 pts)

**Diagram berlapis (layered):**

```
┌─────────────────────────────────────────────────────────┐
│              WEB UI (embedded di Go binary)              │
│  landing · dashboard · staf · absensi · rekap            │
└────────────┬───────────────────────────────┬────────────┘
             │ HTTP REST                     │ SSE
             │ (fetch)                       │ (EventSource)
┌────────────▼───────────────────────────────▼────────────┐
│               BACKEND (Go single binary)                 │
│  handler/ ──► service/attendance.go ──► repo/ + db/      │
│            clinic_settings (jam, toleransi, cooldown)    │
└────────────┬────────────────────────────────────────────┘
             │ HTTP POST /scan (JSON)
             │ WiFi (S5) + HTTPClient (S7)
┌────────────▼────────────────────────────────────────────┐
│              FIRMWARE ESP32 (app_fsm S8)                 │
│  ┌─────────────────────────────────────────────────────┐ │
│  │ app_fsm: IDLE→SCAN→UPLOAD→HASIL / WRITE_HANDSHAKE   │ │
│  └───┬──────────┬──────────┬──────────┬─────────────────┘ │
│      │          │          │          │                   │
│  ┌───▼────┐ ┌───▼────┐ ┌───▼────┐ ┌───▼─────┐             │
│  │ S2     │ │ S3     │ │ S4     │ │ S5-S7  │             │
│  │ drv_   │ │ drv_   │ │ drv_   │ │ net_   │             │
│  │ rfid   │ │display │ │switch_ │ │ wifi/  │             │
│  │ MFRC522│ │SSD1306 │ │buzz    │ │time/api│             │
│  └───┬────┘ └───┬────┘ └───┬────┘ └───┬─────┘             │
│      └──────────┴──────────┴──────────┘                   │
│                    │                                     │
│              ┌─────▼──────┐                               │
│              │ S1 hal_pins│  (Hardware Abstraction Layer) │
│              └─────┬──────┘                               │
└─────────────────────┼────────────────────────────────────┘
                      │ GPIO / SPI / I2C
              ┌───────▼────────┐
              │   HARDWARE     │
              │ ESP32 + MFRC522│
              │ + SSD1306      │
              └────────────────┘
```

**Diagram hierarchy (which calls which):**

```mermaid
graph TD
    A[main.cpp setup/loop] --> B[S8 app_fsm]
    B --> C[S1 hal_pins]
    B --> D[S2 drv_rfid]
    B --> E[S3 drv_display]
    B --> F[S4 drv_switch_buzz]
    B --> G[S5 net_wifi]
    B --> H[S6 net_time]
    B --> I[S7 net_api]
    D --> C
    E --> C
    F --> C
    H --> G
    I --> G
    I --> J[(Backend REST API)]
    J --> K[(Supabase PostgreSQL)]
    L[Dashboard web (Go)] --> J
    L --> K
```

**Diagram FSM detail (S8):**

```mermaid
stateDiagram-v2
    [*] --> IDLE
    IDLE --> SCAN: kartu terdeteksi (poll)
    IDLE --> WRITE_HANDSHAKE: saklar = WRITE
    SCAN --> UPLOAD: UID dibaca + WiFi & NTP OK
    SCAN --> ERROR: WiFi gagal (E1) / NTP gagal (E4)
    UPLOAD --> HASIL: POST /scan sukses
    UPLOAD --> ERROR: server gagal (E2) / UID tidak terdaftar (E3)
    HASIL --> IDLE: setelah 3 detik
    WRITE_HANDSHAKE --> WRITE_TULIS: handshake OK
    WRITE_HANDSHAKE --> IDLE: saklar kembali ke READ (abort)
    WRITE_HANDSHAKE --> ERROR: timeout 10s (E2)
    WRITE_TULIS --> IDLE: kartu tertulis + terdaftar
    WRITE_TULIS --> ERROR: tulis gagal (E5)
    WRITE_TULIS --> IDLE: saklar kembali ke READ (abort)
    ERROR --> IDLE: setelah 3 detik
```

**Alasan partisi modul:**
1. **Hardware Abstraction Layer (S1) terpisah** → jika pin berubah, hanya 1 file diubah.
2. **Driver periferal (S2–S4) tidak tahu logika bisnis** → bisa di-unit-test sendiri.
3. **Modul network (S5–S7) dipisah dari driver** → ganti WiFi→Ethernet cukup ganti S5.
4. **FSM (S8) satu-satunya modul yang tahu alur** → semua transisi state ada di 1 tempat, mudah audit.
5. **Logika penilaian ada di server, bukan firmware** → perubahan jam masuk/toleransi tidak perlu re-flash 100+ alat di lapangan.

---

## Soal 5 — System Development Plan & Testing (20%)

### Modul yang dipilih: **S2 — drv_rfid (MFRC522 RFID Reader)**

### 5a. Driver & software development (10 pts)

**Apa yang dilakukan modul ini:**

Modul `drv_rfid` berkomunikasi dengan reader MFRC522 melalui bus SPI untuk
mendeteksi dan membaca kartu MIFARE 1K (13.56MHz). Tiga fungsi inti:

1. **`poll()`** — mendeteksi kehadiran kartu. Di-rate-limit 200ms agar tidak
   spamming bus SPI. Mengembalikan `true` jika kartu baru terdeteksi.
2. **`bacaUid()`** — membaca 4/7-byte UID dari register MFRC522, konversi ke
   string heksadesimal uppercase (untuk display & debug).
3. **`bacaUidBigint()`** — konversi UID langsung ke `unsigned long long` untuk
   dikirim ke backend sebagai number JSON (cocok dengan kolom `employee.uid bigint`).

**Bagaimana komunikasi dengan modul (level protokol):**

MFRC522 adalah reader **passif** — chip itu sendiri tidak membaca kartu, tapi
menggunakan field RF 13.56MHz untuk memberi daya pada kartu MIFARE pasif
(inductive coupling). Komunikasi ESP32↔MFRC522 via SPI:

```
ESP32 (master)          MFRC522 (slave)
    │                        │
    │  SS = LOW (pilih chip) │
    │───────────────────────►│
    │  SPI write: perintah   │
    │  (MFRC522::PCD_Init)   │
    │───────────────────────►│
    │  MFRC522 set register  │
    │  TxModeReg, RxModeReg, │
    │  TModeReg, TPrescalerReg│
    │◄───────────────────────│
    │                        │
    │  PCD_Request(PICC_REQIDL)│  ← sinyal 0x26 (REQA)
    │───────────────────────►│  → antenna aktif, poll kartu
    │                        │
    │  Jika kartu ada:       │
    │  MIFARE_ReadCardSerial │
    │  → uid.size, uid.uidByte│
    │◄───────────────────────│
    │  SS = HIGH (lepas chip)│
```

**Library MFRC522 (miguelbalboa) — yang sebenarnya terjadi:**

- `MFRC522 mfrc(SS_PIN, RST_PIN)` — konstruktor simpan pin, BELUM inisialisasi.
- `PCD_Init()` — reset MFRC522 via RST pin, set register default,
  `PCD_AntennaOn()`. Setelah ini reader mulai radiasi field RF.
- `PCD_SetAntennaGain(RxGain_max)` — maksimalkan gain receiver untuk jangkauan
  0–5cm yang stabil.
- `PICC_IsNewCardPresent()` — kirim perintah REQA (0x26), cek apakah ada kartu
  yang merespon ATQA. **Non-blocking.**
- `PICC_ReadCardSerial()` — lanjut anti-collision (SELECT), ambil UID & SAK.
  Harus dipanggil setelah `IsNewCardPresent()`.
- `PICC_HaltA()` — perintah kartu masuk state HALT agar tidak dibaca ulang
  berulang kali oleh poll berikutnya.
- `PCD_StopCrypto1()` — matikan enkripsi sesi (wajib setelah operasi crypto).
- `MIFARE_Write(block, buffer, 16)` — autentikasi KeyA lalu tulis 16 byte ke
  blok. Kami pakai untuk mode registrasi kartu.

### 5b. Testing & debugging (10 pts)

**Metode testing bertingkat (dari atomik ke integrasi):**

**Level 1 — Smoke test (verifikasi hardware):**
```
1. Upload sketch test MFRC522 example "ReadNUID"
2. Buka Serial Monitor 115200
3. Tempel kartu → harus muncul: "Card UID: XX XX XX XX"
4. Jika tidak muncul apa-apa:
   → cek wiring SS/RST/MOSI/MISO/SCK (multimeter continuity)
   → cek 3.3V & GND MFRC522 (multimeter)
   → cek antenna tidak putus (visual)
```

**Level 2 — Unit test fungsi `bacaUid()` & `bacaUidBigint()`:**
```cpp
// Test sketch isolasi drv_rfid
void loop() {
  if (drv_rfid::poll()) {
    String uidStr = drv_rfid::bacaUid();
    unsigned long long uidBig = drv_rfid::bacaUidBigint();
    Serial.printf("UID hex: %s | bigint: %llu\n", uidStr.c_str(), uidBig);
    drv_rfid::selesai();
  }
}
```
**Kriteria lulus:** UID hex & bigint konsisten setiap scan kartu yang sama
(deterministik), dan berbeda untuk kartu berbeda.

**Level 3 — Test rate limiting `poll()`:**
```cpp
uint32_t t0 = millis();
int hitung = 0;
while (millis() - t0 < 1000) {
  if (drv_rfid::poll()) hitung++;
}
Serial.printf("Poll count dalam 1 detik: %d\n", hitung);
```
**Kriteria lulus:** tanpa kartu, hitung = 0 (tidak ada false positive).
Dengan kartu ditempel terus, ~5 hitung/detik (1000ms / 200ms interval).

**Level 4 — Test edge cases:**
| Skenario | Expected | Cara test |
|---|---|---|
| Kartu ditempel terlalu cepat (<200ms) | Tidak terbaca (poll rate-limit) | Tempel-cabut cepat berulang |
| Dua kartu sekaligus | Anti-collision, hanya 1 yang dibaca | Tumpuk 2 kartu di reader |
| Kartu selain MIFARE (mis. kartu bank) | Tidak terbaca / error aman | Tempel kartu non-MIFARE |
| Reader dicabut kabelnya saat jalan | SPI error, tidak crash ESP32 | Cabut kabel SS saat FSM running |
| Kartu di jarak > 5cm | Tidak terdeteksi | Angkat kartu perlahan dari reader |

**Level 5 — Test integrasi dengan FSM (S8):**
```
1. Jalankan backend: cd backend && bun src/index.ts
2. Upload firmware ke ESP32
3. Tempel kartu terdaftar → OLED tampil "HADIR" + nama + jam, beep 1x, LED hijau
4. Serial Monitor harus log: [RFID] UID ... [NET] POST /scan ... [NET] OK: ...
5. Cek dashboard → status karyawan berubah jadi "Hadir"
6. Tempel kartu TIDAK terdaftar → OLED "E3 Kartu belum terdaftar", beep 2x, LED merah
7. Cabut WiFi router → scan → OLED "E1 WiFi gagal"
```

**Level 6 — Test mode WRITE (registrasi):**
```
1. Pindah saklar ke WRITE → OLED "MODE REGISTRASI"
2. ESP32 handshake dengan server (GET / health check)
3. Selama handshake, pindah saklar kembali ke READ → HARUS abort (interruptible)
4. Tempel kartu kosong → tertulis + POST /employee → OLED "Kartu terdaftar!"
5. Pindah saklar ke READ, tempel kartu baru → harus terbaca sebagai hadir
```

**Debugging tools yang kami gunakan:**

1. **Serial Monitor (115200 baud)** — logging bertingkat dengan prefix:
   `[HAL]`, `[RFID]`, `[DISPLAY]`, `[NET]`, `[WIFI]`, `[NTP]`, `[FSM]`.
   Setiap modul punya prefix sendiri sehingga mudah difilter.
2. **`Serial.printf()` dengan free heap monitoring:**
   ```cpp
   Serial.printf("Free heap: %u bytes\n", ESP.getFreeHeap());
   ```
   Dipanggil tiap masuk state untuk deteksi memory leak di JSON parsing.
3. **PlatformIO Serial Monitor** dengan filter: `platformio device monitor --filter esp32_exception_decoder`.
   Decode backtrace saat crash (panic handler) ke nomor baris kode.
4. **Wireshark/tcpdump** — capture paket HTTP di jaringan untuk verifikasi
   payload JSON yang dikirim ESP32 benar (`{"uid":1234567,"arah":"masuk",...}`).
5. **curl manual** — test backend endpoint tanpa ESP32:
   ```bash
   curl -X POST http://localhost:8080/scan \
     -H "Content-Type: application/json" \
     -H "X-Device-Secret: DEVICE_KEY" \
     -d '{"uid":"A1B2C3D4","arah":"masuk","waktu":"2026-09-09T08:20:00+07:00","device_id":"test"}'
   ```
6. **OLED sebagai debug display** — kode error E1–E5 berfungsi sebagai
   "stack trace fisik" saat Serial Monitor tidak tersedia (alat terpasang di
   dinding tanpa PC terhubung).

**Metrik keberhasilan modul S2:**
| Metrik | Target |
|---|---|
| False positive rate (scan tanpa kartu) | 0% |
| UID deterministik (kartu sama = UID sama) | 100% |
| Waktu dari tempel kartu → OLED tampil hasil | < 2 detik |
| Rate limit poll | 5 Hz (200ms interval) |
| Tidak ada crash/unhandled exception | 100% selama 1 jam continuous test |
| Free heap setelah 1000 scan | Tidak turun > 10KB (no leak) |

---

## Ringkasan untuk Presentasi (10 menit)

| Menit | Konten |
|---|---|
| 0–2 | Soal 1: Masalah klinik + alur solusi (demo alur di slide) |
| 2–4 | Soal 2: Tabel co-design hardware/software + alasan server-side computation |
| 4–6 | Soal 3: Komponen + skematik (tampilkan drawio) |
| 6–8 | Soal 4: Diagram layered + FSM (tampilkan mermaid) |
| 8–10 | Soal 5: Driver MFRC522 + metode testing (live demo jika memungkinkan) |

**Q&A antisipasi (10 menit):**
- *"Kenapa terlambat dihitung server, bukan di ESP32?"* → Jawaban ada di Soal 2
  tabel: konfigurasi tanpa re-flash, konsistensi timestamp, efisiensi ROM.
- *"Apa yang terjadi jika WiFi mati saat ada scan?"* → FSM masuk state ERROR
  E1, LED merah, beep 2x, kembali ke IDLE, auto-reconnect di background.
- *"Bagaimana jika dua orang scan bersamaan?"* → MFRC522 punya anti-collision
  (SELECT), hanya 1 kartu diproses; scan kedua di poll cycle berikutnya.
- *"Mengapa RFID 13.56MHz bukan 125kHz?"* → 13.56MHz lebih aman (MIFARE
  encryption), standar industri, UID tidak bisa di-cloning dengan reader murah.

---

## Referensi

1. Modul lab CE631L & group project
2. MFRC522 datasheet (NXP) + library miguelbalboa/MFRC522
3. Adafruit SSD1306 library documentation
4. Kontrak status kehadiran v1 (tim backend SunSmile)
5. SunSmile Draf Tabel Komponen & Usecase (revisi dari Software design principle)
