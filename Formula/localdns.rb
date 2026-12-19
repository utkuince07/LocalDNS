# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.38"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.38/LocalDNS-macos-arm64.tar.gz"
      sha256 "a14f770bd67f420c11a9ab135184f7f5a822d612ad80aca016b2b34789687cda"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.38/LocalDNS-macos-amd64.tar.gz"
      sha256 "48bd8f706720a53cf12af4f20f8eb281bf3539ca9150c92f4a07ab1f4b4f5e6d"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.38/LocalDNS-linux-arm64.tar.gz"
      sha256 "0d4010946b5fcdcdfbdfda5f753dfb06ec7ad17c444bc7e2eb194f81b2699409"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.38/LocalDNS-linux-amd64.tar.gz"
      sha256 "681c757d018a5c636bf21aaacb6198bd085814597348f0272b765b3afa429180"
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
