#!/usr/bin/env bash
set -euo pipefail
set -a
. /etc/sunnysmile/env
set +a
exec /opt/sunnysmile/sunnysmile -keepalive
