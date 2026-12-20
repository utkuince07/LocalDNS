# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.41"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.41/LocalDNS-macos-arm64.tar.gz"
      sha256 "89d838e3bbd316ca404b566f2329e2c6f5e0618a1ccc1523657bbcf55f2efd62"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.41/LocalDNS-macos-amd64.tar.gz"
      sha256 "0cb6b15c0235b803c290d86878a32686cc2d3e5d6e9fcbdc1f98e212596a0249"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.41/LocalDNS-linux-arm64.tar.gz"
      sha256 "8f73f71dd229f065fccffe1af6db7b41e73eaa3eb454c93f3689c0b03068804a"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.41/LocalDNS-linux-amd64.tar.gz"
      sha256 "56ee3a917f12238307edad2523f0445407fda9e086af9131ba83ed7f9362a889"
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
