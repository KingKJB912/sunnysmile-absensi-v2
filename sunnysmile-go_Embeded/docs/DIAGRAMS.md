# Diagram Sistem — SunnySmile Go

Render dengan VS Code Markdown Preview Mermaid (`.md`) atau lihat SVG siap pakai
di folder `T6-diagrams/` (root repo). Diagram kuliah versi naratif ada di
`DIAGRAMS-SunSmile.md` (root).

---

## 1. Arsitektur deployment

```mermaid
flowchart LR
    subgraph KOTAK["Kotak Embedded (klinik)"]
        ESP["ESP32 DOIT DevKit V1"]
        RFID["MFRC522<br/>13.56 MHz SPI"]
        LCD["LCD 16x2 I2C<br/>0x27"]
        BTN["Tombol D13<br/>mode/arah"]
        PWR["Adaptor 5V"]
    end

    subgraph VPS["VPS Jakarta (Ubuntu 24.04)"]
        NG["Nginx + Certbot<br/>:443"]
        GO["Go single binary<br/>:8080"]
        WEB["HTML + CSS + JS<br/>di-embed"]
        SSE["SSE hub<br/>(memori)"]
    end

    DB[("Supabase PostgreSQL<br/>Transaction Pooler :6543")]

    PWR --> ESP
    RFID <-->|SPI| ESP
    LCD <-->|I2C| ESP
    BTN --> ESP
    ESP -->|"HTTPS POST /scan<br/>X-Device-Id + Secret"| NG
    NG --> GO
    GO --> WEB
    GO --> SSE
    GO -->|pgx SimpleProtocol| DB
    SSE -->|"SSE /api/events"| ADMIN["Browser admin"]
    NG --> ADMIN
```

## 2. Blok hardware aktual

```mermaid
flowchart LR
    subgraph POWER["Power"]
        USB["USB / VIN 5V"]
        ARD["Arduino UNO<br/>(power LCD 5V saja)"]
    end

    subgraph MCU["ESP32 30-pin"]
        E["ESP32-WROOM-32"]
    end

    subgraph PERIPH["Periferal"]
        R["MFRC522<br/>3.3V"]
        L["LCD 16x2 I2C<br/>5V"]
        B["Push button D13"]
    end

    USB -->|5V| E
    ARD -->|"5V (LCD saja)"| L
    E -->|3V3| R
    E <-->|"SPI SS5 SCK18 MOSI23 MISO19 RST2"| R
    E <-->|"I2C SDA21 SCL22"| L
    B -->|"D13 INPUT_PULLUP"| E
    USB -.->|"GND common"| ARD
```

> Wiring lengkap + aturan GND ada di `hardware/WIRING-ESP32.md`.

## 3. Urutan tap absensi

```mermaid
sequenceDiagram
    actor K as Karyawan
    participant R as MFRC522
    participant E as ESP32
    participant S as Go server
    participant D as Supabase
    participant A as Dashboard (SSE)

    K->>R: tempel kartu
    R->>E: UID (SPI)
    E->>E: cek jam NTP sinkron
    E->>S: POST /scan {uid, arah, waktu, device_id}
    S->>S: verifikasi X-Device-Secret
    S->>D: SELECT staff WHERE uid
    alt UID tidak ada
        S-->>E: 404 {error, line1, line2}
        E->>E: LCD "Kartu blm daftar"
    else UID ada
        S->>D: baca attendance_logs hari ini
        S->>S: tentukan masuk/pulang + telat/cepat
        S->>D: INSERT/UPDATE attendance_logs
        S-->>A: SSE event "tap"
        S-->>E: 200 {line1, line2, status, ...}
        E->>E: LCD nama + status
    end
    Note over E: Gagal kirim → simpan ke LittleFS /queue.txt
```

## 4. Alur ENROLL

```mermaid
sequenceDiagram
    actor AD as Admin
    participant W as Dashboard
    participant S as Go server
    participant E as ESP32

    AD->>W: set mode ENROLL (/admin/staff)
    W->>S: POST /admin/devices/mode
    E->>S: GET /device/pintu-utama/mode (poll 1 s)
    S-->>E: {mode: "enroll"}
    E->>E: LCD "Mode: ENROLL"
    AD->>E: tap kartu baru
    E->>S: POST /enroll {uid, device_id}
    S-->>W: SSE /api/register/stream "card"
    AD->>W: isi nama → simpan
    W->>S: POST /admin/staff/save
    AD->>W: set mode ABSEN
```

## 5. State machine firmware

```mermaid
stateDiagram-v2
    [*] --> BOOT
    BOOT --> WIFI: init LCD/RFID/LittleFS
    WIFI --> ONLINE: WiFi + jam siap
    WIFI --> OFFLINE: WiFi gagal
    OFFLINE --> ONLINE: reconnect
    ONLINE --> STANDBY: poll mode
    STANDBY --> ABSEN_TAP: kartu (mode absen)
    STANDBY --> ENROLL_TAP: kartu (mode enroll)
    ABSEN_TAP --> SEND: jam siap
    SEND --> STANDBY: 200 OK
    SEND --> QUEUE: error / offline
    QUEUE --> STANDBY
    ENROLL_TAP --> STANDBY: UID terkirim
    STANDBY --> STANDBY: short press = mode, long press = arah
```

## 6. Alur data absensi (end-to-end)

```mermaid
flowchart TD
    A["Tap kartu"] --> B["UID + waktu WIB + device"]
    B --> C{"Device key valid?"}
    C -- tidak --> X["401"]
    C -- ya --> D{"UID terdaftar?"}
    D -- tidak --> Y["404"]
    D -- ya --> E{"Sudah ada log hari ini?"}
    E -- belum --> F["status hadir + check_in + late"]
    E -- sudah --> G{"Boleh pulang?<br/>>=4 jam atau lewat jam pulang"}
    G -- ya --> H["check_out + early"]
    G -- tidak --> I["diabaikan / dup"]
    F --> J["SSE tap"]
    H --> J
    J --> K["Dashboard & rekap"]
```

## 7. Skema database (ERD)

```mermaid
erDiagram
    STAFF ||--o{ ATTENDANCE_LOGS : "staff_id"
    STAFF ||--o{ WORK_SCHEDULES : "staff_id"
    ADMINS ||--o{ SESSIONS : "admin_id"
    ADMINS ||--o{ AUDIT_LOGS : "admin_id"
    ADMINS ||--o{ ATTENDANCE_LOGS : "updated_by"

    STAFF {
        bigint id PK
        text uid UK
        text name
        text phone
        text employee_code
        text position
        boolean active
        date join_date
        timestamptz deleted_at
    }
    ATTENDANCE_LOGS {
        bigint id PK
        bigint staff_id FK
        date work_date
        text status
        timestamptz check_in
        timestamptz check_out
        int late_minutes
        int early_minutes
        text source
        text note
        bigint updated_by FK
    }
    WORK_SCHEDULES {
        bigint id PK
        bigint staff_id FK
        date work_date
        text start_time
        text end_time
        text kind
    }
    HOLIDAYS {
        date date PK
        text name
    }
    CLINIC_SETTINGS {
        smallint id PK
        text jam_masuk
        int toleransi_menit
        text jam_pulang
        int cooldown_seconds
        text clinic_name
    }
    DEVICES {
        text device_id PK
        text mode
        text direction
        timestamptz last_seen
        boolean active
    }
    ADMINS {
        bigint id PK
        text username UK
        text password_hash
        text role
        boolean active
    }
    SESSIONS {
        text token_hash PK
        bigint admin_id FK
        timestamptz expires_at
    }
    AUDIT_LOGS {
        bigint id PK
        bigint admin_id FK
        text action
        text entity
        text detail
    }
```

## 8. Siklus status harian

```mermaid
stateDiagram-v2
    [*] --> BELUM: hari kerja
    BELUM --> HADIR: tap masuk
    BELUM --> SAKIT: admin
    BELUM --> IZIN: admin
    BELUM --> CUTI: admin
    BELUM --> ALPHA: lewat hari tanpa catatan
    HADIR --> HADIR: tap pulang
    [*] --> LIBUR: hari libur / jadwal libur
```

## 9. Render lokal

1. Mermaid: VS Code → `Ctrl+Shift+V`.
2. SVG statis: `T6-diagrams/*.svg`.
3. CLI: `npx @mermaid-js/mermaid-cli -i file.md -o out.svg` (opsional, butuh Node —
   bukan bagian dari aplikasi Go).
