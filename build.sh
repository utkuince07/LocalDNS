#!/usr/bin/env bash
# LocalDNS.exe'yi üretir (Windows masaüstü uygulaması). Linux/macOS/WSL/Windows'ta çalışır; Go gerekir.
set -euo pipefail
cd "$(dirname "$0")"
command -v go-winres >/dev/null || go install github.com/tc-hib/go-winres@latest
PATH="$PATH:$(go env GOPATH)/bin"
go-winres make --arch amd64 --in winres/winres.json      # simge, yönetici manifesti, sürüm bilgisi -> .syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o LocalDNS.exe .
echo "Hazır: $(pwd)/LocalDNS.exe"
