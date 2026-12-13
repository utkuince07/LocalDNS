# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://utkuince07.github.io/LocalDNS/"
  version "2.0.29"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.29/LocalDNS-macos-arm64.tar.gz"
      sha256 "5b42cbeca83a41b13e300f6c00ff48e7fe684a98eac6092f98ceaacb6e076855"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.29/LocalDNS-macos-amd64.tar.gz"
      sha256 "fbf7339629b01871af84bb4da78f37c31c4fea5568e659e19b3b478dd3754a4a"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.29/LocalDNS-linux-arm64.tar.gz"
      sha256 "2645e4ef629868486760d597fa305a2e7680c3290d3b0b91f361f93df8282672"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.29/LocalDNS-linux-amd64.tar.gz"
      sha256 "71ab0d35a6a3cef13e6c2e86f81893a76d825c97d1cf871a65d0d1638dafff4a"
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
