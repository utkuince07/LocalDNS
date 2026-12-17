# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.36"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.36/LocalDNS-macos-arm64.tar.gz"
      sha256 "1826d73e216e2f910b6a26f22ee81409ca7762d201b1f3bac256cb9ce3def0b3"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.36/LocalDNS-macos-amd64.tar.gz"
      sha256 "f94f52354dd8daf79e985005276c4f0489b9cf69ec5c3c7593d09c13d1f2a83e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.36/LocalDNS-linux-arm64.tar.gz"
      sha256 "343025e55b7c53b715b432b489f1316217ccb9582cacf53ad205ed8a1251e804"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.36/LocalDNS-linux-amd64.tar.gz"
      sha256 "0cfb7c5264f920e223966daacedea11f13bdf446d31d1a6380680a3be241a59f"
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
