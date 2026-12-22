#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ]; then
  echo "Usage: sudo bash install.sh <domain> [binary]"
  echo "Contoh: sudo bash install.sh absensi.sunnysmile.id ./sunnysmile"
  exit 1
fi

DOMAIN="$1"
BASE_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="${2:-$BASE_DIR/sunnysmile}"

if [ ! -f "$BIN" ]; then
  echo "Binary tidak ditemukan: $BIN"
  exit 1
fi

if [ ! -f /etc/sunnysmile/env ]; then
  echo "Buat /etc/sunnysmile/env dulu dari deploy/env.example, lalu isi DATABASE_URL/DEVICE_KEY/ADMIN_PASSWORD."
  exit 1
fi

if ! id sunnysmile >/dev/null 2>&1; then
  useradd --system --home /opt/sunnysmile --shell /usr/sbin/nologin sunnysmile
fi

install -d -o sunnysmile -g sunnysmile /opt/sunnysmile
install -m 755 "$BIN" /opt/sunnysmile/sunnysmile
install -m 755 "$BASE_DIR/keepalive.sh" /opt/sunnysmile/keepalive.sh
install -m 644 "$BASE_DIR/sunnysmile.service" /etc/systemd/system/sunnysmile.service
install -m 644 "$BASE_DIR/sunnysmile-keepalive.cron" /etc/cron.d/sunnysmile-keepalive

sed "s/__DOMAIN__/$DOMAIN/g" "$BASE_DIR/nginx-sunnysmile.conf" > /etc/nginx/sites-available/sunnysmile
ln -sf /etc/nginx/sites-available/sunnysmile /etc/nginx/sites-enabled/sunnysmile

nginx -t
systemctl daemon-reload
systemctl enable sunnysmile
systemctl restart sunnysmile
systemctl reload nginx

echo "Selesai. Cek:"
echo "  systemctl status sunnysmile --no-pager"
echo "  curl -fsS http://127.0.0.1:8080/healthz"
echo "  sudo certbot --nginx -d $DOMAIN --redirect"
