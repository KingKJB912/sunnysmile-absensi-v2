# API — SunnySmile Go

Base URL lokal: `http://localhost:8080` · produksi: `https://sunnysmile-klinik.web.id`.
Semua JSON `Content-Type: application/json`.

## 1. Autentikasi

| Jenis | Header | Dipakai |
|---|---|---|
| Firmware baru | `X-Device-Key: <DEVICE_KEY>` | `/api/scan` |
| Firmware lama | `X-Device-Secret: <DEVICE_KEY>` atau `DEVICE_KEY_LEGACY` | `/scan` |
| Enroll lama | `X-Device-Id` (tanpa key, kompatibilitas) | `/enroll` |
| Admin | Cookie sesi `sunnysmile_session` | semua `/admin/*`, `/api/events` |

Ganti `DEVICE_KEY` di `.env` lalu flash ulang firmware. `DEVICE_KEY_LEGACY` hanya
untuk masa transisi; kosongkan setelah semua alat memakai key baru.

## 2. Absensi firmware

### `POST /scan` / `POST /api/scan`

Payload (firmware aktif):

```json
{"uid":"A1B2C3D4","arah":"masuk","waktu":"2026-12-18T07:52:00+07:00","device_id":"pintu-utama"}
```

`waktu` opsional; jika kosong server memakai waktu sekarang (WIB).
`arah`: `masuk` (default) / `pulang`. `mode: enroll` akan diarahkan ke register.

Response 200:

```json
{
  "ok": true,
  "line1": "Aisyah Putri",
  "line2": "Masuk 08:20 +20",
  "kind": "masuk",
  "nama": "Aisyah Putri",
  "status": "hadir",
  "terlambat_menit": 20,
  "pulang_cepat_menit": 0,
  "waktu_tercatat": "2026-12-18T08:20:00+07:00"
}
```

`line1`/`line2` dipotong ≤16 karakter untuk LCD.

| Kode | Arti |
|---|---|
| 200 | tercatat |
| 400 | uid tidak valid (4–32 karakter) |
| 401 | device key salah |
| 404 | kartu belum terdaftar (`error`, `line1`, `line2`) |
| 500 | gagal menyimpan |

### `POST /enroll`

```json
{"uid":"7C11DE05","device_id":"pintu-utama"}
```

Menyimpan UID pending (memori, TTL ±10 menit) dan publish SSE `card`. **Tidak**
mencatat absensi. 200 `{ok:true}`.

### `GET /health` / `GET /healthz`

```json
{"ok":true,"service":"sunnysmile-go","time":"2026-12-21T09:00:00+07:00"}
```

`DEBUG_MEM=1` menambahkan statistik heap.

## 3. Mode & arah alat

### `GET /device/{id}/mode`

```json
{"mode":"absen","direction":"masuk"}
```

### `POST /device/{id}/mode`

```json
{"mode":"enroll"}
```

### `POST /device/{id}/direction`

```json
{"direction":"pulang"}
```

Firmware melaporkan arah long-press ke endpoint ini. `POST /api/public/direction`
dipakai tombol arah di landing publik.

## 4. SSE (admin)

| Endpoint | Event |
|---|---|
| `GET /api/events` | `hello`, `tap` (absensi baru), `register`, `device` |
| `GET /api/register/stream` | `card` (UID pending) |
| `GET /api/register/pending` | JSON daftar pending |
| `GET /enroll/pending` | JSON daftar pending (alias firmware) |

Butuh cookie admin. Koneksi tetap hidup (server `WriteTimeout` = 0).

## 5. Halaman admin (form)

| Method + path | Fungsi |
|---|---|
| `POST /login` | login (form-urlencoded) |
| `POST /logout` | keluar |
| `POST /admin/staff/save` | tambah/ubah staf |
| `POST /admin/staff/delete` | hapus permanen staf (form `id` + `confirm` = UID) |
| `POST /admin/staff/{id}/card` | ganti/pasang kartu |
| `POST /admin/staff/pending/dismiss` | buang kartu pending ENROLL |
| `POST /admin/attendance/save` | koreksi / input manual |
| `POST /admin/attendance/delete` | hapus catatan |
| `POST /admin/devices/save` | tambah/ubah device |
| `POST /admin/devices/mode` | set mode alat |
| `POST /admin/schedule/save` | simpan jadwal |
| `POST /admin/schedule/delete` | hapus jadwal |
| `POST /admin/holidays/save` | simpan hari libur |
| `POST /admin/holidays/delete` | hapus hari libur |
| `POST /admin/settings` | simpan pengaturan klinik |
| `POST /admin/security/password` | ganti password |
| `POST /admin/security/profile` | ubah display name |
| `POST /admin/security/sessions/{id}/revoke` | cabut sesi |
| `POST /admin/security/sessions/revoke-others` | cabut sesi lain |
| `POST /admin/report/delete` | hapus rekap bulan |

## 6. Export

| Endpoint | Hasil |
|---|---|
| `GET /admin/report?month=YYYY-MM` | HTML rekap |
| `GET /admin/report.csv?month=YYYY-MM` | CSV UTF-8 BOM |
| `GET /admin/report.xlsx?month=YYYY-MM` | Excel `.xlsx` asli |

## 7. Status publik

`GET /api/public/status` → status alat & identitas klinik untuk landing
(tanpa data pribadi).

## 8. Catatan keamanan

- Origin dicek (`CheckOrigin`) untuk permintaan state-changing.
- Header keamanan dipasang (`SecureHeaders`).
- Login dibatasi 5/menit per IP.
- `/enroll` & `POST /device/{id}/mode` menerima `X-Device-Id` tanpa key (legacy);
  tutup setelah semua firmware di-flash ulang.
