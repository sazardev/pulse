#!/usr/bin/env bash
# Deploys a git ref of Pulse on this machine: build, migrate, restart and
# health-check, rolling back automatically if the app does not come up.
#
# Usage: ./deploy/cloudflare/deploy.sh [ref]     (default: main)
set -euo pipefail

APP_DIR="${APP_DIR:-/home/sazar/Work/pulse}"
REF="${1:-main}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8000/up}"
HEALTH_HOST="${HEALTH_HOST:-pulse-ui.sazardev.stream}"

cd "$APP_DIR"

PREVIOUS="$(git rev-parse --abbrev-ref HEAD)"
if [ "$PREVIOUS" = "HEAD" ]; then
    PREVIOUS="$(git describe --tags --abbrev=0 2>/dev/null || echo main)"
fi

git fetch --tags --force origin
git checkout --force "$REF"

restore() {
    git checkout --force "$PREVIOUS" >/dev/null 2>&1 || true
}
trap restore EXIT

echo "Deploying $REF (was on $PREVIOUS)"

make build
laravel migrate
systemctl --user restart pulse-app

for _ in $(seq 1 30); do
    if curl -fsS -H "Host: $HEALTH_HOST" -o /dev/null "$HEALTH_URL"; then
        echo "Deployed $REF successfully"
        exit 0
    fi
    sleep 2
done

echo "Health check failed for $REF, rolling back to $PREVIOUS" >&2
restore
trap - EXIT
make build
systemctl --user restart pulse-app
exit 1
