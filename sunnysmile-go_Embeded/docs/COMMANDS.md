# Commands — SunnySmile Go

## Go

```powershell
go version                 # butuh Go 1.26+
go mod tidy
go vet ./...
go test -race ./...
go build -trimpath -ldflags="-s -w" -o sunnysmile.exe ./cmd/server
```

Build Linux:

```powershell
$env:CGO_ENABLED="0"
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -trimpath -ldflags="-s -w" -o dist/sunnysmile ./cmd/server
```

## Database / migrasi

Migrasi otomatis saat server start atau seed:

```powershell
go run ./cmd/server -seed-admin
```

Cek migrasi:

```powershell
psql "$env:DATABASE_URL" -c "select version from schema_migrations order by 1;"
```

## Run

```powershell
go run ./cmd/server
# http://localhost:8080
```

## Login & halaman

```powershell
curl -s -o NUL -w "%{http_code}`n" -c cookie.txt -X POST `
  --data-urlencode "username=admin" `
  --data-urlencode "password=PASSWORD_DARI_ENV" `
  http://localhost:8080/login

curl -s -o NUL -w "%{http_code}`n" -b cookie.txt http://localhost:8080/admin
curl -s -o NUL -w "%{http_code}`n" -b cookie.txt http://localhost:8080/admin/security
```

## Ganti password (in-app)

```powershell
curl -s -o NUL -w "%{http_code}`n" -b cookie.txt -c cookie.txt -X POST `
  --data-urlencode "current_password=PASSWORD_LAMA" `
  --data-urlencode "new_password=PASSWORD_BARU_MIN_12" `
  --data-urlencode "confirm_password=PASSWORD_BARU_MIN_12" `
  http://localhost:8080/admin/security/password
```

## Cabut sesi

```powershell
curl -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  http://localhost:8080/admin/security/sessions/ID/revoke

curl -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  http://localhost:8080/admin/security/sessions/revoke-others
```

## Kartu RFID

```powershell
# staf baru + kartu
curl.exe -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  --data-urlencode "name=Nama Staf" --data-urlencode "uid=A1B2C3D4" `
  --data-urlencode "phone=0812" --data-urlencode "join_date=2026-12-18" `
  http://localhost:8080/admin/staff/save

# pasangkan kartu ke staf lama (ganti {id} dengan ID staf)
curl.exe -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  --data-urlencode "uid=A1B2C3D4" `
  http://localhost:8080/admin/staff/1/card

# mode alat
curl.exe -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  --data-urlencode "device_id=pintu-utama" --data-urlencode "mode=enroll" `
  http://localhost:8080/admin/devices/mode
```

## Jadwal & hari libur

```powershell
curl.exe -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  --data-urlencode "staff_id=1" --data-urlencode "date=2026-12-18" `
  --data-urlencode "start_time=07:30" --data-urlencode "end_time=17:00" `
  --data-urlencode "kind=kerja" --data-urlencode "note=shift pagi" `
  http://localhost:8080/admin/schedule/save

curl.exe -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  --data-urlencode "date=2026-12-25" --data-urlencode "name=Natal" `
  http://localhost:8080/admin/holidays/save
```

## Perangkat

```powershell
curl.exe -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  --data-urlencode "device_id=pintu-utama" --data-urlencode "name=Pintu Utama" `
  --data-urlencode "location=Pintu Masuk" --data-urlencode "active=1" `
  http://localhost:8080/admin/devices/save

curl.exe -s -o NUL -w "%{http_code}`n" -b cookie.txt -X POST `
  --data-urlencode "device_id=pintu-utama" --data-urlencode "mode=enroll" `
  http://localhost:8080/admin/devices/mode
```

## SSE dashboard

```powershell
curl.exe -s -N -b cookie.txt http://localhost:8080/api/events
```

## Scan / firmware

```powershell
curl -s -X POST -H "X-Device-Key: DEVICE_KEY" `
  -H "Content-Type: application/json" `
  -d '{"uid":"A1B2C3D4","mode":"attendance"}' `
  http://localhost:8080/api/scan
```

Legacy firmware:

```powershell
curl -s -X POST -H "X-Device-Secret: DEVICE_KEY_LEGACY" `
  -H "Content-Type: application/json" `
  -d '{"uid":"A1B2C3D4","arah":"masuk","waktu":"2026-12-18T07:52:00+07:00","device_id":"pintu-utama"}' `
  http://localhost:8080/scan
```

## Keepalive Supabase

```bash
sudo /opt/sunnysmile/keepalive.sh
```

## Export Excel & hapus rekap

```powershell
curl.exe -b cookie.txt -o rekap.xlsx `
  "https://sunnysmile-klinik.web.id/admin/report.xlsx?month=2026-12"

curl.exe -b cookie.txt -X POST `
  --data-urlencode "month=2026-12" `
  https://sunnysmile-klinik.web.id/admin/report/delete
```

## Smoke test

```powershell
$env:ADMIN_PASSWORD="PASSWORD_DARI_ENV"
$env:DEVICE_KEY="DEVICE_KEY"
.\scripts\smoke.ps1
```

## Debug memori

```powershell
$env:DEBUG_MEM="1"
go run ./cmd/server
curl http://localhost:8080/healthz
```

## ESP32 (saat uji USB)

1. Pastikan laptop & ESP32 di hotspot/WiFi yang sama.
2. `API_URL` firmware: `http://IP_LAPTOP:8080/scan`.
3. `DEVICE_SECRET` = `DEVICE_KEY` atau biarkan `DEVICE_KEY_LEGACY` aktif.
4. Buka Serial Monitor 115200, cek `WiFi`, `NTP`, `api`, `tap`.
5. Izinkan port 8080 di Windows Firewall.
