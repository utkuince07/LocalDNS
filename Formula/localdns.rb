# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://utkuince07.github.io/LocalDNS/"
  version "2.0.31"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.31/LocalDNS-macos-arm64.tar.gz"
      sha256 "e5514dd3bedd6f0cdfebd52f8f5dbe031dc1837c92cd7cb98ee568273f7193a3"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.31/LocalDNS-macos-amd64.tar.gz"
      sha256 "7b169dbb9814ba3f10baa5289fee89ee0752c14d12aa4bf7beb4ca03b0221a45"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.31/LocalDNS-linux-arm64.tar.gz"
      sha256 "cba8922fe010d12cd81a3eb2303742a3a3f57a7dc7fe8e2ed01c055db55352c6"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.31/LocalDNS-linux-amd64.tar.gz"
      sha256 "eb483fefe56306b5603bb558e1ca69efdea18bed085f64a0e118da00c7079185"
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
