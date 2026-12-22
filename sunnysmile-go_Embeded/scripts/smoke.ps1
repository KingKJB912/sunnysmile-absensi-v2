# Smoke test versi Windows (curl.exe). Jalankan server di localhost:8080 dulu.
# Pakai: .\scripts\smoke.ps1
param(
  [string]$Base = "http://localhost:8080",
  [string]$DeviceKey = $(if ($env:DEVICE_KEY) { $env:DEVICE_KEY } else { "dev-device-key" }),
  [string]$Uid = "A1B2C3D4",
  [string]$AdminUser = $(if ($env:ADMIN_USERNAME) { $env:ADMIN_USERNAME } else { "admin" }),
  [string]$AdminPass = $(if ($env:ADMIN_PASSWORD) { $env:ADMIN_PASSWORD } else { "DevAdmin-2026!smile" })
)

$script:pass = 0
$script:fail = 0
$body = Join-Path $env:TEMP "sunnysmile-smoke-body.txt"
$cookie = Join-Path $env:TEMP "sunnysmile-smoke-cookie.txt"
$jsonScan = Join-Path $env:TEMP "sunnysmile-smoke-scan.json"
$jsonUnknown = Join-Path $env:TEMP "sunnysmile-smoke-unknown.json"
$jsonRegister = Join-Path $env:TEMP "sunnysmile-smoke-register.json"
$jsonEnroll = Join-Path $env:TEMP "sunnysmile-smoke-enroll.json"
$jsonFiles = @($jsonScan, $jsonUnknown, $jsonRegister, $jsonEnroll)

# PowerShell 5.1 membuang tanda kutip saat argumen native; kirim JSON lewat file.
[IO.File]::WriteAllText($jsonScan, "{`"uid`":`"$Uid`",`"mode`":`"attendance`"}")
[IO.File]::WriteAllText($jsonUnknown, '{"uid":"ZZZZZZZZ","mode":"attendance"}')
[IO.File]::WriteAllText($jsonRegister, '{"uid":"A1B2C3D4","mode":"register"}')
[IO.File]::WriteAllText($jsonEnroll, '{"uid":"A1B2C3D4","device_id":"pintu-utama"}')

function Get-Code([string[]]$CurlArgs) {
  $out = & curl.exe -s -o $body -w "%{http_code}" @CurlArgs
  return [int]$out
}

function Check([string]$Name, [int]$Want, [int]$Got) {
  if ($Got -eq $Want) {
    Write-Host ("OK   {0,-40} {1}" -f $Name, $Got)
    $script:pass++
  } else {
    Write-Host ("FAIL {0,-40} got={1} want={2}" -f $Name, $Got, $Want) -ForegroundColor Red
    $script:fail++
  }
}

try {
  Check "GET /healthz" 200 (Get-Code @("$Base/healthz"))
  Check "GET / (handshake firmware)" 200 (Get-Code @("$Base/"))
  Check "POST /scan tanpa key" 401 (Get-Code @(
    "-X", "POST", "-H", "Content-Type: application/json",
    "--data-binary", "@$jsonScan", "$Base/api/scan"))

  $key = "X-Device-Key: $DeviceKey"
  Check "POST /scan kartu tak dikenal" 404 (Get-Code @(
    "-X", "POST", "-H", $key, "-H", "Content-Type: application/json",
    "--data-binary", "@$jsonUnknown", "$Base/api/scan"))
  Check "POST /enroll mode register" 200 (Get-Code @(
    "-X", "POST", "-H", $key, "-H", "Content-Type: application/json",
    "--data-binary", "@$jsonRegister", "$Base/api/scan"))
  Check "POST /enroll firmware lama" 200 (Get-Code @(
    "-X", "POST", "-H", "X-Device-Id: pintu-utama", "-H", "Content-Type: application/json",
    "--data-binary", "@$jsonEnroll", "$Base/enroll"))

  Check "POST /login" 303 (Get-Code @(
    "-c", $cookie, "-X", "POST",
    "--data-urlencode", "username=$AdminUser",
    "--data-urlencode", "password=$AdminPass", "$Base/login"))
  Check "GET /admin dengan cookie" 200 (Get-Code @("-b", $cookie, "$Base/admin"))
  Check "GET /admin/staff dengan cookie" 200 (Get-Code @("-b", $cookie, "$Base/admin/staff"))
  Check "GET /admin/report dengan cookie" 200 (Get-Code @("-b", $cookie, "$Base/admin/report"))

  Check "POST /api/scan absensi" 200 (Get-Code @(
    "-X", "POST", "-H", $key, "-H", "Content-Type: application/json",
    "--data-binary", "@$jsonScan", "$Base/api/scan"))
  Get-Content $body -Raw -ErrorAction SilentlyContinue | Write-Host
} finally {
  Remove-Item ($jsonFiles + @($body, $cookie)) -ErrorAction SilentlyContinue
}

Write-Host ""
Write-Host ("Hasil: {0} lolos, {1} gagal" -f $script:pass, $script:fail)
if ($script:fail -gt 0) { exit 1 }
