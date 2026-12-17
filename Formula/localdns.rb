# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.34"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.34/LocalDNS-macos-arm64.tar.gz"
      sha256 "34777e27d8616f70f7edb449ebfce7fc14e920ba0ee16f45198365c5f02b3111"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.34/LocalDNS-macos-amd64.tar.gz"
      sha256 "a21d24c91edc4cd744d5585228d64efd7b00b5f25c5cdaf3d38a850f8f8bdd80"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.34/LocalDNS-linux-arm64.tar.gz"
      sha256 "256ad4489201c7c27240ce1761cde62c5a7b4c3b9b99f309d5f7530b9be031f1"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.34/LocalDNS-linux-amd64.tar.gz"
      sha256 "42e48d4e79ec667aa46f1be353185bbe14124155153d96adf88eb7b5186e127b"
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
