# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.44"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.44/LocalDNS-macos-arm64.tar.gz"
      sha256 "4039109e07b18cbdb1c6a09dc5c6cc1119e7c78f86abe38b91c6fd8107501705"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.44/LocalDNS-macos-amd64.tar.gz"
      sha256 "098235d11a4b20f6adc17a44d5b986cb8a2670b1f932f8288ca917943a83a3ae"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.44/LocalDNS-linux-arm64.tar.gz"
      sha256 "6f93e593c8b977ef83988798ee539a4d8f2ec6be88ab92af938f830e78788792"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.44/LocalDNS-linux-amd64.tar.gz"
      sha256 "7fb17935ebfb3104a67205132cadd2b0d8d661614bb837deec4302225e966105"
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
