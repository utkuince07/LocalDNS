# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://localdns.vercel.app/"
  version "2.0.47"
  license "MIT"

  # macOS: evrensel program (Apple Silicon + Intel); Linux: tek dosya (x86_64 + ARM64)
  on_macos do
    url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.47/LocalDNS-macos.tar.gz"
    sha256 "9c0a7ad4c79f0493ee60c3ffc9d74a747948c5a604f3d6b16bfe26b4108df353"
  end

  on_linux do
    url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.47/LocalDNS-linux.run"
    sha256 "dff82973c8fb89beea6c2a31c2cab40f51a0f3d8c869864055e37553b02c2096"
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
