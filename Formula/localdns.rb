# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.49"
  license "MIT"

  # macOS: evrensel program (Apple Silicon + Intel); Linux: tek dosya (x86_64 + ARM64)
  on_macos do
    url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.49/LocalDNS-macos.tar.gz"
    sha256 "a6a70ddded1289a6a74383ff1389e6535ef190bf69f11377d1fe44d3d397b9ac"
  end

  on_linux do
    url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.49/LocalDNS-linux.run"
    sha256 "f98c940562c4bd52b1735722d288a98870802804992a1552ff6e19aa283633f8"
  end

  def install
    if OS.mac?
      bin.install "localdns"
      doc.install "OKUBENI.txt"
    else
      # tek dosyadan bu işlemcinin programını çıkarır (SHA-256 özeti doğrulanır)
      bin.mkpath
      with_env(LOCALDNS_EXTRACT: (bin/"localdns").to_s) { system "sh", "LocalDNS-linux.run" }
    end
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
