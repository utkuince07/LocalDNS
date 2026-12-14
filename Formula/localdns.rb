# Homebrew formülü (macOS ve Linux). Kurulum:
#   brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
#   brew install localdns
# Bu dosya her sürümde packaging/update.sh ile yeniden yazılır.
class Localdns < Formula
  desc "Secure DNS, Discord and blocked sites without a VPN server"
  homepage "https://utkuince07.github.io/LocalDNS/"
  version "2.0.32"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.32/LocalDNS-macos-arm64.tar.gz"
      sha256 "0ac0d51a983e7424e4df242f001983c2efe777579b85337eae16f72550c744e1"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.32/LocalDNS-macos-amd64.tar.gz"
      sha256 "53ab5feadd43d869ef82ed88e2b41a9565e74db3fc60c2fbcc5f261ab55679e7"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.32/LocalDNS-linux-arm64.tar.gz"
      sha256 "f5c5df52c05f4c0691618d57eae324de3b58210f91b5c70081cd5fe2163c581d"
    end
    on_intel do
      url "https://github.com/utkuince07/LocalDNS/releases/download/v2.0.32/LocalDNS-linux-amd64.tar.gz"
      sha256 "04718f90a54a7caa66cd88790de4c571afde0004d9ffbe6f68971a4d417cdfc6"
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
