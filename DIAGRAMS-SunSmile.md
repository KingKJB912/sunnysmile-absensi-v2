# SunSmile — Diagram Software & Skematik

Dokumen tugas (Soal 3 & 4). Diagram sistem terbaru: `sunnysmile-go_Embeded/docs/DIAGRAMS.md`.
Buka di VS Code dengan Mermaid Preview.

---

## 1. Layered Architecture (Soal 4b)

```mermaid
graph TB
    subgraph "UI (embedded di binary Go)"
        L1["html/template + CSS + JS<br/>landing · admin · SSE"]
    end
    subgraph "BACKEND (Go single binary)"
        L2["handler/<br/>route, JSON, HTML, CSV/XLSX"]
        L3["service/attendance.go<br/>masuk, pulang, telat, cooldown"]
        L4["repo/ + db/<br/>pgx SimpleProtocol"]
        L5["middleware/<br/>sesi, device key, origin"]
    end
    subgraph "FIRMWARE ESP32"
        L6["main.cpp<br/>loop: kartu + tombol + mode"]
        L7["WiFi · NTP · HTTPClient · LittleFS"]
        L8["MFRC522 · LCD 16x2 I2C"]
    end
    subgraph "HARDWARE"
        L10["ESP32 + MFRC522<br/>LCD + tombol D13"]
    end

    L1 -->|"HTTP + SSE"| L2
    L2 --> L3
    L3 --> L4
    L2 -.-> L5
    L6 -->|HTTP POST /scan| L2
    L6 --> L7
    L6 --> L8
    L8 -->|GPIO / SPI / I2C| L10
    L4 --> DB[("Supabase PostgreSQL")]
```

---

## 2. Module Hierarchy (Soal 4b)

```mermaid
graph TD
    A["cmd/server main.go"] --> B["handler.Routes"]
    A --> C["db.Connect + Migrate"]
    A --> D["service.New"]
    B --> E["scan.go /admin /report"]
    D --> F["repo.Store"]
    F --> G[("Supabase")]
    B --> H["sse.Hub"]
    B --> I["web.Templates + web.Static"]
    J["ESP32 main.cpp"] --> K["POST /scan"]
    K --> E
    L["Browser admin"] -->|SSE /api/events| H
```

---

## 3. Finite State Machine Firmware (Soal 4b)

```mermaid
stateDiagram-v2
    [*] --> BOOT
    BOOT --> WIFI: init LCD/RFID/FS
    WIFI --> ONLINE: WiFi + jam siap
    WIFI --> OFFLINE: WiFi gagal
    OFFLINE --> ONLINE: reconnect
    ONLINE --> STANDBY: poll mode
    STANDBY --> ABSEN: kartu (mode absen)
    STANDBY --> ENROLL: kartu (mode enroll)
    ABSEN --> SEND: jam siap
    SEND --> STANDBY: 200 / queued
    ENROLL --> STANDBY: UID terkirim
    STANDBY --> STANDBY: short=mode, long=arah
```

---

## 4. Skematik Hardware — ASCII (rakitan aktual)

```
                ┌─────────────────────────────┐
                │        ADAPTOR 5V           │
                └──────┬──────────────┬───────┘
                       │ 5V           │ GND common
        ┌──────────────┼──────────────┼─────────────────┐
        │              │              │                 │
 ┌──────▼─────┐  ┌─────▼──────┐  ┌────▼─────┐   ┌───────▼─────┐
 │  MFRC522   │  │   ESP32    │  │ LCD 16x2 │   │ TOMBOL D13  │
 │  3.3V      │  │  DevKit 30 │  │ I2C 0x27 │   │ ke GND      │
 │            │  │            │  │ 5V       │   │ (pull-up)   │
 │ SS   ──────┼──┤ D5  (5)    │  │          │   │             │
 │ RST  ──────┼──┤ D2  (2)    │  │          │   └──────┬──────┘
 │ SCK  ──────┼──┤ D18 (18)   │  │          │          │
 │ MOSI ──────┼──┤ D23 (23)   │  │          │   ┌──────▼──────┐
 │ MISO ──────┼──┤ D19 (19)   │  │          │   │ D13 (GPIO13)│
 │ VCC  ──────┼──┤ 3V3        │  │          │   └─────────────┘
 │ GND  ──────┼──┤ GND        │  │          │
 └────────────┘  │            │  │          │
                 │ SDA21 ─────┼──┤ SDA      │
                 │ SCL22 ─────┼──┤ SCL      │
                 │ GND   ─────┼──┤ GND      │
                 └────────────┘  └──────────┘
```

> Arduino UNO hanya dipakai sebagai **power LCD 5V** saat uji bench; di dalam
> kotak, LCD diberi 5V dari adaptor. Tidak ada jalur data ke Arduino.

## 5. Skematik Hardware — Mermaid

```mermaid
flowchart LR
    subgraph POWER["Power"]
        AD["Adaptor 5V"]
    end
    subgraph MCU["ESP32 DevKit 30-pin"]
        ESP["ESP32-WROOM-32"]
    end
    subgraph PERIPH["Periferal"]
        RFID["MFRC522 3.3V"]
        LCD["LCD 16x2 I2C 0x27"]
        BTN["Tombol D13"]
    end
    AD -->|5V| ESP
    AD -->|5V| LCD
    ESP -->|"3V3"| RFID
    ESP <-->|"SPI SS5 RST2 SCK18 MOSI23 MISO19"| RFID
    ESP <-->|"I2C SDA21 SCL22"| LCD
    BTN -->|"D13 INPUT_PULLUP"| ESP
    AD -.->|GND common| RFID
    AD -.->|GND common| LCD
    AD -.->|GND common| BTN
```

---

## 6. Alur Sistem — End to End (Soal 1b)

```mermaid
sequenceDiagram
    actor Karyawan
    participant ESP32
    participant RFID as MFRC522
    participant LCD as LCD 16x2
    participant Server as Go server
    participant DB as Supabase
    participant Dash as Dashboard

    Karyawan->>RFID: tempel kartu MIFARE
    RFID->>ESP32: UID via SPI
    ESP32->>ESP32: cek WiFi + jam
    ESP32->>Server: POST /scan {uid, arah, waktu, device_id}
    Server->>DB: SELECT staff WHERE uid
    alt UID tidak ditemukan
        Server-->>ESP32: 404
        ESP32->>LCD: "Kartu blm daftar"
    else UID ditemukan
        Server->>DB: baca/tulis attendance_logs
        Server->>Server: hitung telat / pulang cepat
        Server-->>ESP32: 200 {line1, line2, status}
        ESP32->>LCD: nama + status
        Server-->>Dash: SSE "tap"
    end
```

---

## 7. Database (Soal 3/4 backend)

```mermaid
erDiagram
    STAFF ||--o{ ATTENDANCE_LOGS : "staff_id"
    STAFF ||--o{ WORK_SCHEDULES : "staff_id"
    ADMINS ||--o{ SESSIONS : "admin_id"
    ADMINS ||--o{ AUDIT_LOGS : "admin_id"

    STAFF {
        bigint id PK
        text uid UK
        text name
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
    }
    DEVICES {
        text device_id PK
        text mode
        text direction
        timestamptz last_seen
    }
```

---

## 8. Cara Membuka Diagram

1. **Mermaid:** buka file ini di VS Code, `Ctrl+Shift+V` (extension markdown-mermaid).
2. **SVG statis:** `T6-diagrams/*.svg`.
3. **Diagrams.net:** buat file `.drawio` dan gambar ulang dari ASCII di atas.
