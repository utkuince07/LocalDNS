#!/usr/bin/env bash
# LocalDNS.exe'yi üretir (Windows masaüstü uygulaması). Linux/macOS/WSL/Windows'ta çalışır; Go gerekir.
# WIN_ARCH=arm64 ./build.sh: Windows on ARM (Snapdragon) için; uiapp/LocalDNS-UI.exe de ARM64 olmalı.
set -euo pipefail
cd "$(dirname "$0")"
command -v go-winres >/dev/null || go install github.com/tc-hib/go-winres@latest
PATH="$PATH:$(go env GOPATH)/bin"
VERSION=${APP_VERSION:-dev}   # sürümde etiketten gelir (v2.0.2 -> 2.0.2); uygulama güncellemeyi buna göre denetler
WINRES_VER=()
[ "$VERSION" != dev ] && WINRES_VER=(--product-version "$VERSION.0" --file-version "$VERSION.0")
ARCH=${WIN_ARCH:-amd64}
go-winres make --arch amd64,arm64 --in winres/winres.json "${WINRES_VER[@]}"   # simge, manifest (asInvoker: izin gerekince program kendisi ister), sürüm bilgisi -> .syso
# Tauri penceresi (desktop/, CI'da Windows'ta derlenir) uiapp/ altındaysa LocalDNS.exe'ye gömülür;
# yoksa yerleşik WebView2 penceresi kullanılır.
TAGS=()
if [ -f uiapp/LocalDNS-UI.exe ]; then
  TAGS=(-tags tauri); echo "Tauri penceresi gömülüyor: uiapp/LocalDNS-UI.exe"
  # özet derlemede hesaplanır: motor açılışta dosyanın tamamını okumak zorunda kalmaz
  sha256sum uiapp/LocalDNS-UI.exe | cut -d' ' -f1 > uiapp/LocalDNS-UI.exe.sha256
fi
GOOS=windows GOARCH=$ARCH CGO_ENABLED=0 go build "${TAGS[@]}" -trimpath -ldflags "-H windowsgui -s -w -X main.appVersion=$VERSION" -o LocalDNS.exe .
echo "Hazır: $(pwd)/LocalDNS.exe"
