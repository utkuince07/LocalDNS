# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.43"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.43/LocalDNS-macos-arm64.tar.gz"
      sha256 "75abef89585849a37a5519aaec05e4e8735210d2dceeac03d4e6026ea7dfc818"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.43/LocalDNS-macos-amd64.tar.gz"
      sha256 "b80db354f8c80465f65f7e706846181b7ccf6d5ed0ece4f26b6cd463425e5359"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.43/LocalDNS-linux-arm64.tar.gz"
      sha256 "42ab6ac5797077c9cb51ecf9b0b677086d88072a0ea9632aacdd9ee8be4c468c"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.43/LocalDNS-linux-amd64.tar.gz"
      sha256 "5a494c3b8f2c7ed1f443aa950032f1b5554440bb90435b7b93aaae7d331d9344"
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
