# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.42"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.42/LocalDNS-macos-arm64.tar.gz"
      sha256 "578b1d015191cce7a86e865a58a503cda7e8b4a41b0cd648a989618ee9f34637"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.42/LocalDNS-macos-amd64.tar.gz"
      sha256 "f2b02486948a162452c1f48b490c5e9352f2aaa018edeb1719442c9fb96d6982"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.42/LocalDNS-linux-arm64.tar.gz"
      sha256 "dc84c780079c4546c56b77d36d465013d57b16f8d81a43312c1dc3f093d06d27"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.42/LocalDNS-linux-amd64.tar.gz"
      sha256 "b705a844da150cd8d71940a8e514ca5fe4490798892b1c47ddfc5a9c8f8cc9f2"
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
