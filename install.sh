#!/bin/sh
# LocalDNS kurulumu (Linux ve macOS): en son sürümü GitHub'dan indirir, SHA-256 özetini doğrular ve
# /usr/local/bin/localdns olarak kurar. Kullanım:
#   curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh | sh
# Sonra: sudo localdns
set -eu
REPO=utkuince07/LocalDNS
DEST=${LOCALDNS_DEST:-/usr/local/bin}
case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=macos ;;
  *) echo "Bu betik Linux ve macOS içindir. Windows ve Android: https://github.com/$REPO/releases/latest" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) echo "Desteklenmeyen işlemci: $(uname -m) (yalnızca 64 bit: amd64, arm64)" >&2; exit 1 ;;
esac
# Apple Silicon'da Rosetta altında çalışan kabuk x86_64 der: gerçek işlemciyi sor
if [ "$os" = macos ] && [ "$arch" = amd64 ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ]; then
  arch=arm64
fi
pkg="LocalDNS-$os-$arch.tar.gz"
base="https://github.com/$REPO/releases/latest/download"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM
echo "İndiriliyor: $pkg"
curl -fsSL --proto =https --tlsv1.2 "$base/$pkg" -o "$tmp/$pkg"
curl -fsSL --proto =https --tlsv1.2 "$base/SHA256SUMS.txt" -o "$tmp/SHA256SUMS.txt"
want=$(awk -v f="$pkg" '$2==f {print $1}' "$tmp/SHA256SUMS.txt")
if command -v sha256sum >/dev/null 2>&1; then
  got=$(sha256sum "$tmp/$pkg" | awk '{print $1}')
else
  got=$(shasum -a 256 "$tmp/$pkg" | awk '{print $1}')
fi
if [ -z "$want" ] || [ "$want" != "$got" ]; then
  echo "SHA-256 özeti uyuşmadı; kurulmadı." >&2
  exit 1
fi
tar xzf "$tmp/$pkg" -C "$tmp"
SUDO=""
if [ ! -w "$DEST" ] && [ "$(id -u)" != 0 ]; then
  SUDO=sudo
  echo "$DEST klasörüne yazmak için yönetici şifresi istenebilir."
fi
$SUDO mkdir -p "$DEST"
$SUDO install -m 0755 "$tmp/LocalDNS/localdns" "$DEST/localdns"
echo
echo "Kuruldu: $DEST/localdns"
echo "Başlatmak için:  sudo localdns"
echo "Arayüz tarayıcıda kendiliğinden açılır (yeniden açmak için yine: sudo localdns)."
