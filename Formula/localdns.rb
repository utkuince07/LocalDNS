# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://utkuince07.github.io/LocalDNS/"
  version "2.0.27"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.27/LocalDNS-macos-arm64.tar.gz"
      sha256 "0bf519c9836d6fb3d22b202e211f5e535e6611d1117699a4e0505674e45d81e0"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.27/LocalDNS-macos-amd64.tar.gz"
      sha256 "50150ac0428a1d80d3c641e7206bfd63a5f5139139829eaa78fe251620f4c23c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.27/LocalDNS-linux-arm64.tar.gz"
      sha256 "3a196faa084b3e02fbaefe431b8f475d6dff69bcb8b342da3693bc12d0dbac48"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.27/LocalDNS-linux-amd64.tar.gz"
      sha256 "ef02c028e0e158373c33ab2b73bfe58c9f0cf10fd6602976080a1df71fbe7697"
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
