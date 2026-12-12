# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://utkuince07.github.io/LocalDNS/"
  version "2.0.28"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.28/LocalDNS-macos-arm64.tar.gz"
      sha256 "0b25e0b33a3ff2e7e28aec26d513920457fa5c3a26d7e30fd4a0183a08a5e445"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.28/LocalDNS-macos-amd64.tar.gz"
      sha256 "406e236e428f6f32f82777483c407c5b5825f7e47c07aa20f7c86b565635503b"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.28/LocalDNS-linux-arm64.tar.gz"
      sha256 "9d8f1e25858a5aac76b6dcaf7a2b126c960802a340ec4ed092e4d551d70dea87"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.28/LocalDNS-linux-amd64.tar.gz"
      sha256 "3ef3cf1346ce08f0e870884d7fedefcc2ff22d79b0913fa1d54be8c990271e19"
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
