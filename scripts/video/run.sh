#!/usr/bin/env bash
# Sitedeki tanıtım videosunu baştan kaydeder: web/public/video/tanitim-{tr,en}.{mp4,webm,webp}
# Elle çalışır: bash scripts/video/run.sh [sürüm]. Gerekenler: Go, Node, Python 3, ffmpeg, Playwright (Chromium). Linux'ta.
# Sesli anlatım: Chatterbox (pip) ve huggingface.co'daki modeli; kurulanlar TTS_CACHE'te (varsayılan ~/.cache/localdns-tts).
# Hazır sesler varsa NARR_DIR=<klasör> (içinde nar-tr, nar-en) ile seslendirme atlanır.
# Motor deneme kipinde (-dry) ve ayrı portlarda çalışır: sistemin DNS ayarına dokunulmaz.
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
VERSION=${1:-}
[ -n "$VERSION" ] || VERSION=$(git -C "$ROOT" describe --tags --abbrev=0 2>/dev/null || echo v0.0.0)
VERSION=${VERSION#v}
WORK=$(mktemp -d)
PIDS=()
cleanup() { for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null || true; done; pkill -f "vite preview --port 4179" 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT

echo "== Seslendirme"
# TTS_ENGINE=chatterbox (varsayılan, doğal ses) ya da piper (hızlı, daha robotik)
TTS=${TTS_CACHE:-$HOME/.cache/localdns-tts}
ENGINE=${TTS_ENGINE:-chatterbox}
mkdir -p "$TTS"
if [ "$ENGINE" = chatterbox ]; then
  [ -x "$TTS/cb/bin/python" ] || { python3 -m venv "$TTS/cb" && "$TTS/cb/bin/pip" -q install chatterbox-tts faster-whisper "av>=14" "setuptools<81"; }
  PY="$TTS/cb/bin/python"
else
  [ -x "$TTS/venv/bin/piper" ] || { python3 -m venv "$TTS/venv" && "$TTS/venv/bin/pip" -q install piper-tts; }
  HF=https://huggingface.co/rhasspy/piper-voices/resolve/main
  for v in tr/tr_TR/dfki/medium/tr_TR-dfki-medium en/en_US/ryan/high/en_US-ryan-high; do
    n=$(basename "$v")
    [ -s "$TTS/$n.onnx" ] || { curl -fsSL -o "$TTS/$n.onnx" "$HF/$v.onnx" && curl -fsSL -o "$TTS/$n.onnx.json" "$HF/$v.onnx.json"; }
  done
  PY=python3
fi
for L in tr en; do
  if [ -n "${NARR_DIR:-}" ] && [ -s "$NARR_DIR/nar-$L/durations.json" ]; then cp -r "$NARR_DIR/nar-$L" "$WORK/"; continue; fi
  TTS_ENGINE=$ENGINE PIPER="$TTS/venv/bin/piper" HF_HUB_DISABLE_XET=1 "$PY" "$ROOT/scripts/video/tts.py" "$L" "$TTS" "$WORK/nar-$L"
done

echo "== Motor ($VERSION, deneme kipi)"
(cd "$ROOT" && CGO_ENABLED=0 go build -ldflags "-X main.appVersion=$VERSION" -o "$WORK/localdns" .)
mkdir -p "$WORK/data"
LOCALAPPDATA="$WORK/data" "$WORK/localdns" -dry -no-open -no-tray \
  -port 15353 -ui 18053 -tls 18443 -proxy 18153 > "$WORK/engine.log" 2>&1 &
PIDS+=($!)
for _ in $(seq 1 40); do curl -fs -o /dev/null http://127.0.0.1:18053/ && break; sleep 0.5; done
KEY=$(cat "$WORK/data/LocalDNS/system/ui.key")

echo "== Site"
(cd "$ROOT/web" && { [ -d node_modules ] || npm ci --no-audit --no-fund; } && npx vite build > "$WORK/site.log" 2>&1)
(cd "$ROOT/web" && exec npx vite preview --port 4179 --strictPort > "$WORK/preview.log" 2>&1) &
PIDS+=($!)

echo "== Sahne"
mkdir -p "$WORK/serve/fonts"
cp "$ROOT/scripts/video/director.html" "$WORK/serve/"
cp "$ROOT"/web/node_modules/@fontsource-variable/inter/files/inter-latin{,-ext}-opsz-normal.woff2 "$WORK/serve/fonts/"
cp -r "$ROOT/android/assets" "$WORK/serve/android"
python3 -m http.server 4199 --bind 127.0.0.1 --directory "$WORK/serve" > "$WORK/serve.log" 2>&1 &
PIDS+=($!)
for _ in $(seq 1 40); do curl -fs -o /dev/null http://localhost:4179/ && curl -fs -o /dev/null http://127.0.0.1:4199/director.html && break; sleep 0.5; done

mkdir -p "$ROOT/web/public/video"
for L in tr en; do
  echo "== Kayıt ($L)"
  STAGE=http://127.0.0.1:4199/director.html UI_URL="http://127.0.0.1:18053/#k=$KEY" SITE=http://localhost:4179/ \
    ANDROID=http://127.0.0.1:4199/android/app.html LANG=$L VERSION="$VERSION" OUT="$WORK/$L" NARR="$WORK/nar-$L/durations.json" node "$ROOT/scripts/video/record.js"
done
# kayıtlar tek tek (kare düşmesin), kodlama ikisi birden
echo "== Kodlama"
ENC=()
for L in tr en; do
  python3 "$ROOT/scripts/video/encode.py" "$WORK/$L" "$ROOT/web/public/video/tanitim-$L" "$WORK/nar-$L" &
  ENC+=($!)
done
for p in "${ENC[@]}"; do wait "$p"; done
echo "== Bitti: web/public/video"
