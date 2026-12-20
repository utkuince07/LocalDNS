# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.40"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.40/LocalDNS-macos-arm64.tar.gz"
      sha256 "a30af6c8230f6771e7c10fc4cf04ebefc71ab47548430282d7390ef3cacce077"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.40/LocalDNS-macos-amd64.tar.gz"
      sha256 "07b14c8a0683a0af4fa26fc35c73af4644c8ded70ad9b6cb26e146d41168d8cc"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.40/LocalDNS-linux-arm64.tar.gz"
      sha256 "788a4aabbd1112eeb203a616e3dcbb0a4dba12fc9c37475f582cef00e4579b44"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.40/LocalDNS-linux-amd64.tar.gz"
      sha256 "d7d6bad4af6049c3965bd253a5b769660bf1afdc637f1d0f492195ee87ee3045"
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
