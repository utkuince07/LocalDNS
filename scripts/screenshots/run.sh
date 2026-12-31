#!/usr/bin/env bash
# README ve sitedeki ekran görüntülerini baştan üretir: docs/screenshots/{windows-demo.gif, android-app-v2.png,
# en-home.png, en-settings.png, site-tr.png, site-en.png, banner-tr.png, banner-en.png}. Sürüm iş akışından sonra GitHub Actions çalıştırır
# (.github/workflows/screenshots.yml); elle de çalışır: bash scripts/screenshots/run.sh [sürüm]
# Gerekenler: Go, Node, Python 3 + Pillow, ffmpeg, Playwright (Chromium). Linux'ta.
# Motor deneme kipinde (-dry) ve ayrı portlarda çalışır: sistemin DNS ayarına dokunulmaz.
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
VERSION=${1:-}
[ -n "$VERSION" ] || VERSION=$(git -C "$ROOT" describe --tags --abbrev=0 2>/dev/null || echo v0.0.0)
VERSION=${VERSION#v}
WORK=$(mktemp -d)
OUT="$ROOT/docs/screenshots"
PIDS=()
cleanup() { for p in "${PIDS[@]}"; do $SUDO kill "$p" 2>/dev/null || true; done; pkill -f "vite preview --port 4189" 2>/dev/null || true; $SUDO rm -rf "$WORK"; }
SUDO=""; [ "$(id -u)" = 0 ] || SUDO="sudo"
trap cleanup EXIT

echo "== Motor ($VERSION, deneme kipi)"
(cd "$ROOT" && CGO_ENABLED=0 go build -ldflags "-X main.appVersion=$VERSION" -o "$WORK/localdns" .)
mkdir -p "$WORK/data"
$SUDO env LOCALAPPDATA="$WORK/data" "$WORK/localdns" -dry -no-open -no-tray \
  -port 15353 -ui 18053 -tls 18443 -proxy 18153 > "$WORK/engine.log" 2>&1 &
PIDS+=($!)
for _ in $(seq 1 40); do curl -fs -o /dev/null http://127.0.0.1:18053/ && break; sleep 0.5; done
KEY=$($SUDO cat "$WORK/data/LocalDNS/system/ui.key")

echo "== Site"
(cd "$ROOT/web" && { [ -d node_modules ] || npm ci --no-audit --no-fund; } && npx vite build > "$WORK/site.log" 2>&1)
(cd "$ROOT/web" && exec npx vite preview --port 4189 --strictPort > "$WORK/preview.log" 2>&1) &
PIDS+=($!)
for _ in $(seq 1 40); do curl -fs -o /dev/null http://localhost:4189/ && break; sleep 0.5; done

echo "== Görüntüler"
NP=$(npm root -g)
if ! NODE_PATH="$NP" node -e "require('playwright')" 2>/dev/null; then
  npm i --prefix "$WORK/pw" --no-audit --no-fund playwright >/dev/null
  NP="$WORK/pw/node_modules"
  (cd "$WORK/pw" && npx playwright install --with-deps chromium >/dev/null)
fi
NODE_PATH="$NP" UI_URL="http://127.0.0.1:18053/#k=$KEY" SITE_URL="http://localhost:4189/" \
  ANDROID="$ROOT/android/assets/app.html" VERSION="$VERSION" WORK="$WORK" node "$ROOT/scripts/screenshots/shots.js"

python3 "$ROOT/scripts/screenshots/compose.py" "$WORK" "$OUT"
V=$(ls "$WORK"/vid/*.webm | head -1)
ffmpeg -loglevel error -y -ss 0.6 -t 9.8 -i "$V" \
  -vf "fps=12,scale=360:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=80:stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=4:diff_mode=rectangle" \
  "$OUT/windows-demo.gif"
echo "== Tamam: $OUT"
ls -la "$OUT"
