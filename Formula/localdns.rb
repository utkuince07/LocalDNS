# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.35"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.35/LocalDNS-macos-arm64.tar.gz"
      sha256 "b1e5c7b08af2f93d5164985e17f9fce9cde9b2f68809085161ee083c7bc06820"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.35/LocalDNS-macos-amd64.tar.gz"
      sha256 "5ea4a6828c455c375231953615c7cc980e6892f90264ddfd18d2edc2c4426dd8"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.35/LocalDNS-linux-arm64.tar.gz"
      sha256 "2ec76f28010ab4f91432e24ce57bc7ec7c1545ebb40d7f899e6945bf939bd237"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.35/LocalDNS-linux-amd64.tar.gz"
      sha256 "a750607021452dcc4e55132a64c8e283b499c9e8fb6fa1b92329724588d01308"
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
