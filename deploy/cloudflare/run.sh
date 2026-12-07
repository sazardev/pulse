#!/usr/bin/env bash
# Arranca Pulse en modo producción detrás de Cloudflare Tunnel.
# Uso: ./deploy/cloudflare/run.sh
set -euo pipefail

cd "$(dirname "$0")/../.."

: "${PUBLIC_HOST:=pulse-ui.sazardev.stream}"
: "${WS_HOST:=pulse-socket.sazardev.stream}"

export APP_ENV=production
export APP_DEBUG=false
export APP_URL="https://${PUBLIC_HOST}"
export SESSION_SECURE_COOKIE=true
export REVERB_HOST=127.0.0.1
export REVERB_PORT=8080
export REVERB_SCHEME=http
export REVERB_APP_ALLOWED_ORIGINS="${PUBLIC_HOST}"

# El frontend lleva las URLs de Reverb incrustadas en el build.
VITE_REVERB_HOST="${WS_HOST}" VITE_REVERB_PORT=443 VITE_REVERB_SCHEME=https npm run build

go build -o app .

./app serve --port 8000 &
SERVER=$!
./app queue:work &
WORKER=$!
./app reverb:start &
REVERB=$!

trap 'kill "$SERVER" "$WORKER" "$REVERB" 2>/dev/null' EXIT

echo "Pulse: http://127.0.0.1:8000  ->  https://${PUBLIC_HOST}"
echo "Reverb: ws://127.0.0.1:8080   ->  wss://${WS_HOST}"

wait
