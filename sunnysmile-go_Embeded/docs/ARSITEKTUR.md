# Arsitektur — SunnySmile Go

Status: produksi (`sunnysmile-klinik.web.id`). Usecase: UC1–UC13.

## 1. Ringkasan

```
[ESP32 + MFRC522 + LCD 16×2]                 [VPS Jakarta]
        │  HTTP/HTTPS POST /scan                 │
        │  header X-Device-Id + Secret           │
        └───────────────────────────────────────►│  Go :8080 (1 binary)
                                                 │   ├─ REST/HTML admin + landing
                                                 │   ├─ SSE /api/events
                                                 │   ├─ SSE /api/register/stream
                                                 │   └─ auto-migrate SQL
                                                 │        │ pgx (SimpleProtocol)
                                                 │        ▼
                                                 │  Supabase PostgreSQL (pooler 6543)
        ┌────────────────────────────────────────┘
        │  browser admin ──HTTPS──► Nginx + Certbot ──► Go :8080
```

- **Satu proses Go** menangani semua: halaman, API, SSE, template & aset di-embed
  (`//go:embed`). Tidak ada Node, Redis, MQTT, broker, atau Postgres lokal.
- **Tidak ada WebSocket.** Realtime memakai SSE satu arah (server → browser).
- **Firmware** cukup HTTP. Fallback offline: antrian `LittleFS /queue.txt`.
- **Supabase** menyimpan semua data; VPS hanya menjalankan binary + Nginx.

## 2. Lapisan kode

| Lapisan | Paket | Tanggung jawab |
|---|---|---|
| Entry | `cmd/server` | flag `-seed-admin`/`-keepalive`, migrasi, HTTP server, shutdown |
| Konfigurasi | `internal/config` | env + `.env`, zona `Asia/Jakarta`, port |
| Database | `internal/db` | pgxpool, `SimpleProtocol`, runner migrasi |
| Domain | `internal/domain` | model data |
| Repo | `internal/repo` | query PostgreSQL |
| Service | `internal/service` | aturan absensi (masuk/pulang/telat/cooldown) |
| SSE | `internal/sse` | hub event dashboard & kartu pending |
| Handler | `internal/handler` | route, HTML template, JSON, CSV/XLSX |
| Middleware | `internal/middleware` | sesi admin, device key, origin, header keamanan |
| UI | `web/` | template + CSS + JS, di-embed ke binary |

## 3. Alur tap (UC1/UC2)

1. ESP32 bangun → WiFi → NTP (atau header `Date` server) → `GET /health`.
2. Loop: polling kartu + `pollMode()` tiap 1 detik.
3. Kartu terdeteksi → `POST /scan {uid, arah, waktu, device_id}`.
4. Go: verifikasi device key → cari staf → tentukan masuk/pulang → simpan
   `attendance_logs` → publish SSE `tap`.
5. Respons `{line1, line2, status, late_minutes, ...}` → LCD 2×16.
6. Gagal WiFi/HTTP → payload masuk `queue.txt`; dikirim ulang saat online.

Detail: [DIAGRAMS.md](DIAGRAMS.md), [API.md](API.md), [FIRMWARE.md](FIRMWARE.md).

## 4. Kenapa desain ini

| Keputusan | Alasan |
|---|---|
| Go single binary | RAM ±7–25 MB, deploy = copy 1 file, tanpa runtime Node |
| HTTP langsung (bukan MQTT) | payload kecil, cukup; tidak butuh broker; firewall RS ramah |
| SSE (bukan WebSocket) | cukup satu arah; satu koneksi per admin; mudah di reverse proxy |
| Supabase pooler | tidak perlu merawat Postgres; backup otomatis |
| Aturan di server | alat tetap "bodoh"; ganti jam/toleransi tanpa flash ulang |
| LCD 16×2 | terbaca jelas di kotak; modul I2C murah |

## 5. Batasan yang diketahui

- SSE pending kartu & event disimpan di memori → hanya cocok **satu instance**.
  Kalau nanti multi-instance, pindahkan `internal/sse` ke tabel/Redis.
- Firmware memakai TLS `setInsecure()` (tanpa pin CA). Risiko MITM rendah untuk
  jaringan klinik, tapi bukan verifikasi sertifikat penuh.
- `POST /enroll` & `POST /device/{id}/mode` masih menerima `X-Device-Id` tanpa key
  demi kompatibilitas firmware lama.
- Koreksi absensi mencatat `updated_by` + `note`, belum before/after JSON.
