# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.37"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.37/LocalDNS-macos-arm64.tar.gz"
      sha256 "8faa9a03ae24b0e06de2d52301e724611410f18af442447d8630937d3ea780b5"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.37/LocalDNS-macos-amd64.tar.gz"
      sha256 "ae8ee9fc3c327809bbfa911958330c9cf3445813deaa3a9a9bc1ab5ee61c13f3"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.37/LocalDNS-linux-arm64.tar.gz"
      sha256 "9b8725c077b04652af922681a18a912d65565cc01c3e01ebfa1e7b379a0d3f6b"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.37/LocalDNS-linux-amd64.tar.gz"
      sha256 "42a7c1d62be74b4983d5d5cfd6d3e5f3c0bdd3970571177d72743d4e066fb7dd"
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
