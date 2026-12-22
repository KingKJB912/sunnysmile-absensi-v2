#!/usr/bin/env sh
# Smoke test endpoint absensi. Jalankan server di localhost:8080 dulu.
# Pakai: BASE=http://localhost:8080 DEVICE_KEY=dev-device-key UID=A1B2C3D4 sh scripts/smoke.sh
set -u

BASE="${BASE:-http://localhost:8080}"
KEY="${DEVICE_KEY:-dev-device-key}"
UID_VALUE="${UID:-A1B2C3D4}"
ADMIN_USER="${ADMIN_USER:-${ADMIN_USERNAME:-admin}}"
ADMIN_PASS="${ADMIN_PASS:-${ADMIN_PASSWORD:-DevAdmin-2026!smile}}"

PASS=0
FAIL=0
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

check() {
  name="$1"
  want="$2"
  got="$3"
  if [ "$got" = "$want" ]; then
    printf 'OK   %-38s %s\n' "$name" "$got"
    PASS=$((PASS + 1))
  else
    printf 'FAIL %-38s got=%s want=%s\n' "$name" "$got" "$want"
    FAIL=$((FAIL + 1))
  fi
}

code() { curl -s -o "$TMP/body" -w '%{http_code}' "$@"; }

check "GET /healthz" 200 "$(code "$BASE/healthz")"
check "GET / (handshake firmware)" 200 "$(code "$BASE/")"
check "POST /scan tanpa key" 401 "$(code -X POST -H 'Content-Type: application/json' \
  -d '{"uid":"A1B2C3D4","mode":"attendance"}' "$BASE/api/scan")"
check "POST /scan kartu tak dikenal" 404 "$(code -X POST -H "X-Device-Key: $KEY" \
  -H 'Content-Type: application/json' -d '{"uid":"ZZZZZZZZ","mode":"attendance"}' "$BASE/api/scan")"
check "POST /enroll mode register" 200 "$(code -X POST -H "X-Device-Key: $KEY" \
  -H 'Content-Type: application/json' -d '{"uid":"A1B2C3D4","mode":"register"}' "$BASE/api/scan")"
check "POST /enroll firmware lama" 200 "$(code -X POST -H 'X-Device-Id: pintu-utama' \
  -H 'Content-Type: application/json' -d '{"uid":"A1B2C3D4","device_id":"pintu-utama"}' "$BASE/enroll")"

# Login admin → cookie → dashboard.
check "POST /login" 303 "$(code -c "$TMP/cookie" -X POST \
  --data-urlencode "username=$ADMIN_USER" --data-urlencode "password=$ADMIN_PASS" "$BASE/login")"
check "GET /admin dengan cookie" 200 "$(code -b "$TMP/cookie" "$BASE/admin")"
check "GET /admin/staff dengan cookie" 200 "$(code -b "$TMP/cookie" "$BASE/admin/staff")"
check "GET /admin/report dengan cookie" 200 "$(code -b "$TMP/cookie" "$BASE/admin/report")"

# Tap absensi (butuh staf dengan UID tersebut; kalau belum ada → 404 wajar).
check "POST /api/scan absensi" 200 "$(code -X POST -H "X-Device-Key: $KEY" \
  -H 'Content-Type: application/json' -d "{\"uid\":\"$UID_VALUE\",\"mode\":\"attendance\"}" "$BASE/api/scan")"
cat "$TMP/body"; printf '\n'

printf '\nHasil: %d lolos, %d gagal\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
