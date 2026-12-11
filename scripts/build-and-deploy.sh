#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if [ -f "$ROOT_DIR/scripts/.deploy.env" ]; then
  # shellcheck disable=SC1091
  source "$ROOT_DIR/scripts/.deploy.env"
fi

TARGET_HOST="${TARGET_HOST:-}"
PROXY_PORT="${PROXY_PORT:-8099}"
VERSION="${VERSION:-2.5.0-full-ble}"
BUILD_DIR="$ROOT_DIR/build"
BUILD_ONLY=0

if [ "${1:-}" = "--build-only" ]; then
  BUILD_ONLY=1
fi

mkdir -p "$BUILD_DIR"

echo "==> Running unit tests..."
(
  cd "$ROOT_DIR/TeslaBleHttpProxy"
  GOTOOLCHAIN=auto go test ./...
)

echo "==> Cross-compiling TeslaBleHttpProxy (linux/arm64, version=$VERSION)..."
(
  cd "$ROOT_DIR/TeslaBleHttpProxy"
  GOTOOLCHAIN=auto CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
    go build -trimpath \
    -ldflags="-s -w -X github.com/wimaha/TeslaBleHttpProxy/config.Version=$VERSION" \
    -o "$BUILD_DIR/TeslaBleHttpProxy" .
)
ls -lh "$BUILD_DIR/TeslaBleHttpProxy"

if [ "$BUILD_ONLY" -eq 1 ]; then
  echo "==> Build-only complete."
  exit 0
fi

if [ -z "$TARGET_HOST" ]; then
  echo "ERROR: Set TARGET_HOST env var or create scripts/.deploy.env (see scripts/.deploy.env.example)." >&2
  exit 1
fi

echo "==> Deploying to $TARGET_HOST..."
tar -C "$BUILD_DIR" -cf - TeslaBleHttpProxy | ssh -o BatchMode=yes -o ConnectTimeout=5 "$TARGET_HOST" '
set -e
mkdir -p /tmp/tesla-deploy
tar -C /tmp/tesla-deploy -xf -
chmod 755 /tmp/tesla-deploy/TeslaBleHttpProxy
chown root:root /tmp/tesla-deploy/TeslaBleHttpProxy
/etc/init.d/tesla-ble-proxy stop || true
mv /tmp/tesla-deploy/TeslaBleHttpProxy /usr/local/bin/TeslaBleHttpProxy
rmdir /tmp/tesla-deploy
/etc/init.d/tesla-ble-proxy start
sleep 2
ps w | grep TeslaBleHttpProxy | grep -v grep
'

echo "==> Verifying /api/proxy/1/status..."
curl -fsS --max-time 5 "http://${TARGET_HOST#*@}:${PROXY_PORT}/api/proxy/1/status"
echo ""
