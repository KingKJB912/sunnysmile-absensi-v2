# Arsitektur Ringkas — SunnySmile

Dokumen lengkap: [sunnysmile-go_Embeded/docs/ARSITEKTUR.md](../sunnysmile-go_Embeded/docs/ARSITEKTUR.md).
Diagram: [docs/DIAGRAMS.md](../sunnysmile-go_Embeded/docs/DIAGRAMS.md).

## Topologi

```
[Alat dalam kotak]                      [VPS Jakarta]
 ESP32 + MFRC522 + LCD 16×2 ──HTTPS──► Nginx :443 ──► Go :8080
      │  POST /scan                                        │
      │  X-Device-Id + Secret                              ▼
      │                                              Supabase Postgres
      └─ offline: LittleFS /queue.txt                (pooler 6543)
```

- **Go single binary**: web admin, landing, API firmware, SSE, template & aset
  ter-embed. Tidak ada Node/Bun/Redis/MQTT.
- **SSE** (`/api/events`, `/api/register/stream`) menggantikan WebSocket.
- **Aturan absensi di server** (maski/pulang/telat/cooldown), alat hanya membaca UID.

## Alur tap

1. ESP32 baca UID → `POST /scan {uid, arah, waktu, device_id}`.
2. Go verifikasi device key → cari staf → tentukan masuk/pulang → simpan.
3. Respons `{line1, line2, status, late_minutes, ...}` → LCD.
4. Dashboard admin update via SSE.

## Hardware aktual (dalam kotak)

| Komponen | Pin |
|---|---|
| MFRC522 | SS=D5(5), RST=D2(2), SCK=D18, MOSI=D23, MISO=D19, VCC 3V3 |
| LCD 16×2 I2C | SDA=D21, SCL=D22, VCC 5V, alamat 0x27 |
| Tombol mode | D13 → GND (`INPUT_PULLUP`) |
| Power | adaptor 5V; Arduino hanya power LCD saat uji |

Wiring lengkap & aturan GND: [`hardware/WIRING-ESP32.md`](../hardware/WIRING-ESP32.md).
