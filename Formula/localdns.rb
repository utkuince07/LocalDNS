# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://utkuince07.github.io/LocalDNS/"
  version "2.0.30"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.30/LocalDNS-macos-arm64.tar.gz"
      sha256 "2d81269a025649c1a0b20a46658385dcb5b5bbb0ca2803f10e407bc42a2be14f"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.30/LocalDNS-macos-amd64.tar.gz"
      sha256 "c1a1f31ef3f0e2fd5b483925e76de44a1f9e65445b97c8be4b9511333293598c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.30/LocalDNS-linux-arm64.tar.gz"
      sha256 "329ade07804a900574211fbdd3d1116b3e181db4ef39a9810372b9147e94d4a0"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.30/LocalDNS-linux-amd64.tar.gz"
      sha256 "803b1cc544a261de00b3738f15443dd9bab9b11b3a8b7640404496c37c3c5e15"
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
