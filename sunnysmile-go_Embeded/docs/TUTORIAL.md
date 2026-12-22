# Tutorial — Pasang dari Nol (Lokal)

Usecase: UC4–UC13. Prasyarat: Go 1.26+, PlatformIO, akun Supabase.

## 0. Ringkas

```
Supabase → .env → go run -seed-admin → go run → login → staf → kartu → tap → rekap
```

## 1. Siapkan Supabase

1. Buat project Supabase (region **Singapore**).
2. *Project Settings → Database → Connection string* → pilih
   **Transaction Pooler** (port **6543**).
3. Jangan menambahkan `?pgbouncer=true` — aplikasi membuangnya.

## 2. Konfigurasi

```powershell
cd D:\Sunnysmile_Embeded_Project\sunnysmile-go_Embeded
Copy-Item .env.example .env
notepad .env
```

```ini
DATABASE_URL=postgresql://postgres.<ref>:<password>@aws-0-ap-southeast-1.pooler.supabase.com:6543/postgres?sslmode=require
PORT=8080
SESSION_TTL_HOURS=8
DEVICE_KEY=key-panjang-baru
DEVICE_KEY_LEGACY=sunnysmile-dev-001
ADMIN_USERNAME=admin
ADMIN_PASSWORD=password-minimal-12
```

> Password Supabase dengan karakter khusus (`: # ? @ %`) harus di-percent-encode.

## 3. Migrasi + admin pertama

```powershell
go run ./cmd/server -seed-admin
```

Membuat tabel (idempotent) dan admin dari `ADMIN_USERNAME`/`ADMIN_PASSWORD`
(min 12 karakter). Sesi lama dicabut.

## 4. Jalankan

```powershell
go run ./cmd/server
```

Buka <http://localhost:8080> (landing) dan <http://localhost:8080/login>.

## 5. Isi data awal

1. `/admin/settings` → nama klinik, jam masuk/pulang, toleransi, cooldown.
2. `/admin/staff` → tambah staf (nama, UID kartu, NIP, jabatan).
3. `/admin/schedule` → isi jadwal kerja beberapa hari.
4. `/admin/holidays` → tambah hari libur (opsional).

## 6. Sambungkan alat

1. Cari IP laptop:

   ```powershell
   ipconfig
   ```

2. Izinkan port 8080 (PowerShell **Administrator**):

   ```powershell
   New-NetFirewallRule -DisplayName "SunnySmile 8080" `
     -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow
   ```

3. `firmware/esp32-absensi/src/config.h`:

   ```c
   #define WIFI_SSID "HOTSPOT_2G"
   #define WIFI_PASS "PASSWORD"
   #define DEVICE_SECRET "SAMA_DENGAN_DEVICE_KEY"
   #define API_URL "http://IP_LAPTOP:8080/scan"
   ```

4. Flash & monitor:

   ```powershell
   cd firmware\esp32-absensi
   pio run -t upload
   pio device monitor -b 115200
   ```

5. Pastikan log: `[api] ... -> 200`, `[jam] siap`.

## 7. Uji end-to-end

1. `/admin/staff` → mode **ENROLL**.
2. Tap kartu baru → muncul di pending → isi nama → simpan.
3. Mode **ABSEN** → tap → LCD nama + status.
4. `/admin/attendance` → catatan muncul.
5. `/admin/report?month=YYYY-MM` → rekap + unduh CSV/XLSX.

## 8. Verifikasi cepat

```powershell
go vet ./...
go test -race ./...
Invoke-RestMethod http://localhost:8080/healthz
```

## 9. Lanjut

- Hosting: [HOSTING.md](HOSTING.md)
- Operasional: [OPERASIONAL.md](OPERASIONAL.md)
- Alat & kotak: [HARDWARE-GUIDE.md](HARDWARE-GUIDE.md)
