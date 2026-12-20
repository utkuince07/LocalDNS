# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.39"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.39/LocalDNS-macos-arm64.tar.gz"
      sha256 "d9d74ab6f977d297fd4324c9212dba5ba145a63f4be276c8ed1249ca15302204"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.39/LocalDNS-macos-amd64.tar.gz"
      sha256 "87fc63cc2cbc0dab3c95803059a809abe7a498b78b6b58ad8f2e8c41acc0e86f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.39/LocalDNS-linux-arm64.tar.gz"
      sha256 "0c40b624ce043ccf176604da5d35e751a24b756fc8d9285a53312bc6ae25ae02"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.39/LocalDNS-linux-amd64.tar.gz"
      sha256 "5adabde4b7d9618db73de792a52de3f838e638938d44bc147eb3abc83802e885"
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
