# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.45"
  license "MIT"

  # macOS: evrensel program (Apple Silicon + Intel); Linux: tek dosya (x86_64 + ARM64)
  on_macos do
    url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.45/LocalDNS-macos.tar.gz"
    sha256 "8cbe4234421b38ad1a54fdd38007ddf87cbcdee04f4a17fb84834671034974ca"
  end

  on_linux do
    url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.45/LocalDNS-linux.run"
    sha256 "7256774754126ecec208548c78616c8c1b01c5ee49bd9294255f898f13f300e4"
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
