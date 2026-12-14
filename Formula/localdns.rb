# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://utkuince07.github.io/LocalDNS/"
  version "2.0.33"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.33/LocalDNS-macos-arm64.tar.gz"
      sha256 "be9ac39d53c6e4cb033eeec49d01eb71a134e7a33dc7ee5503c84525b9a3d672"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.33/LocalDNS-macos-amd64.tar.gz"
      sha256 "30fa65a89f286036d8c5e2155b86dbd5b024a2379812db9ea8f768a10b1089a6"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.33/LocalDNS-linux-arm64.tar.gz"
      sha256 "a59e30afa102b5382df0440954529239bf002c23e57def524b0577e55ad53289"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.33/LocalDNS-linux-amd64.tar.gz"
      sha256 "b429d28d28bbcd3b5d8cc5c5a6f4619be8d758e5d813a5fe3f166d2e2c256bdd"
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
