#!/usr/bin/env bash
# Paket tanımlarını bir sürüme göre yazar: Homebrew formülü (Formula/localdns.rb) ve winget bildirimleri
# (packaging/winget/<sürüm>/). Sürüm iş akışı (release.yml) yayımdan sonra çalıştırır; elle de çalışır:
#   packaging/update.sh 2.0.28 SHA256SUMS.txt
set -euo pipefail
V=${1:?sürüm, ör. 2.0.28}
SUMS=${2:?SHA256SUMS.txt yolu}
cd "$(dirname "$0")/.."
REPO=utkuince07/LocalDNS
DL="https://github.com/$REPO/releases/download/v$V"
sum() { awk -v f="$1" '$2==f || $2=="*"f {print $1}' "$SUMS"; }
for f in LocalDNS-Setup.exe LocalDNS-macos-arm64.tar.gz LocalDNS-macos-amd64.tar.gz LocalDNS-linux-arm64.tar.gz LocalDNS-linux-amd64.tar.gz; do
  [ -n "$(sum "$f")" ] || { echo "$SUMS içinde $f yok" >&2; exit 1; }
done

cat > Formula/localdns.rb <<RB
# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "$V"
  license "MIT"

  on_macos do
    on_arm do
      url "$DL/LocalDNS-macos-arm64.tar.gz"
      sha256 "$(sum LocalDNS-macos-arm64.tar.gz)"
    end
    on_intel do
      url "$DL/LocalDNS-macos-amd64.tar.gz"
      sha256 "$(sum LocalDNS-macos-amd64.tar.gz)"
    end
  end

  on_linux do
    on_arm do
      url "$DL/LocalDNS-linux-arm64.tar.gz"
      sha256 "$(sum LocalDNS-linux-arm64.tar.gz)"
    end
    on_intel do
      url "$DL/LocalDNS-linux-amd64.tar.gz"
      sha256 "$(sum LocalDNS-linux-amd64.tar.gz)"
    end
  end

  def install
    bin.install "localdns"
    doc.install "OKUBENI.txt"
  end

  def caveats
    <<~EOS
      Başlatmak için (sistemin DNS ayarı root ister):
        sudo localdns
      Arayüz tarayıcıda açılır: http://127.0.0.1:8053
      Güncellemek için: brew upgrade localdns
    EOS
  end

  test do
    assert_match "arayüz", shell_output("#{bin}/localdns -h 2>&1")
  end
end
RB

W=packaging/winget/$V
rm -rf packaging/winget && mkdir -p "$W"
ID=utkuince07.LocalDNS
MV=1.6.0
cat > "$W/$ID.yaml" <<Y
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.version.$MV.schema.json
PackageIdentifier: $ID
PackageVersion: $V
DefaultLocale: tr-TR
ManifestType: version
ManifestVersion: $MV
Y
cat > "$W/$ID.installer.yaml" <<Y
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.installer.$MV.schema.json
PackageIdentifier: $ID
PackageVersion: $V
# Kurulum dosyası imzalı programın kendisidir; winget onu taşınabilir program olarak "localdns" adıyla kurar
InstallerType: portable
Commands:
- localdns
MinimumOSVersion: 10.0.17763.0
Installers:
- Architecture: x64
  InstallerUrl: $DL/LocalDNS-Setup.exe
  InstallerSha256: $(sum LocalDNS-Setup.exe | tr a-f A-F)
$(if [ -n "$(sum LocalDNS-Setup-arm64.exe)" ]; then printf -- '- Architecture: arm64\n  InstallerUrl: %s\n  InstallerSha256: %s' "$DL/LocalDNS-Setup-arm64.exe" "$(sum LocalDNS-Setup-arm64.exe | tr a-f A-F)"; fi)
ManifestType: installer
ManifestVersion: $MV
Y
cat > "$W/$ID.locale.tr-TR.yaml" <<Y
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.defaultLocale.$MV.schema.json
PackageIdentifier: $ID
PackageVersion: $V
PackageLocale: tr-TR
Publisher: LocalDNS
PublisherUrl: https://github.com/$REPO
PublisherSupportUrl: https://github.com/$REPO/issues
PackageName: LocalDNS
PackageUrl: https://localdns.vercel.app/
License: MIT
LicenseUrl: https://github.com/$REPO/blob/main/LICENSE
ShortDescription: VPN'siz Discord, erişim engelli siteler, güvenli DNS ve reklam engelleme.
Description: |-
  LocalDNS bilgisayarda çalışan küçük bir programdır. Adresleri şifreli DNS (DoH) ile çözer ve HTTPS bağlantısının
  ilk paketini bölerek Discord'u ve erişim engelli siteleri açar. Hesap ve sunucu yoktur; trafik hiçbir yere gönderilmez.
Tags:
- dns
- doh
- discord
- dpi
- adblock
- privacy
ReleaseNotesUrl: https://github.com/$REPO/releases/tag/v$V
ManifestType: defaultLocale
ManifestVersion: $MV
Y
cat > "$W/$ID.locale.en-US.yaml" <<Y
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.locale.$MV.schema.json
PackageIdentifier: $ID
PackageVersion: $V
PackageLocale: en-US
Publisher: LocalDNS
PackageName: LocalDNS
License: MIT
ShortDescription: Discord and blocked websites without a VPN, plus secure DNS and ad blocking.
Description: |-
  LocalDNS is a small program that runs on your computer. It resolves names with encrypted DNS (DoH) and splits the
  first packet of HTTPS connections so Discord and blocked websites open. No account, no server; no traffic leaves
  for a third-party relay.
Tags:
- dns
- doh
- discord
- dpi
- adblock
- privacy
ManifestType: locale
ManifestVersion: $MV
Y
echo "Yazıldı: Formula/localdns.rb, $W/"
