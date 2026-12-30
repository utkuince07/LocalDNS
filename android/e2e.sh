#!/usr/bin/env bash
# Android uçtan uca deneme (emülatörde, CI): APK'yı kurar, hızlı ayar kutucuğuyla bağlanır, VPN arayüzünün açıldığını,
# adların çözüldüğünü ve sitelere bağlanılabildiğini denetler, bağlantıyı keser ve her şeyin kapandığını doğrular.
# Kullanım: android/e2e.sh LocalDNS.apk   (adb'ye bağlı bir cihaz ya da emülatör gerekir)
set -uo pipefail
APK=${1:-LocalDNS.apk}
CLS=com.localdns.app
PKG=${PKG:-$CLS}   # deneme paketi (TEST_ID=1): PKG=com.localdns.deneme
TILE=$PKG/$CLS.ToggleTile
FAIL=0

# Her adb komutunun bir süre sınırı var: emülatör çökerse betik "waiting for device" diye sonsuza dek beklemez
# timeout adb'yi PATH'te kendisi arar ve "~" içeren girdileri açamaz: tam yolu bir kez bul
ADB=$(type -P adb || true)
[ -x "$ADB" ] || ADB="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}/platform-tools/adb"
[ -x "$ADB" ] || { echo "::error::adb bulunamadı"; exit 1; }
adb() { timeout 120 "$ADB" "$@"; }
gone() { [ "$(timeout 10 "$ADB" get-state 2>/dev/null)" != device ]; }
say() { echo "== $*"; }
bad() { echo "::error::$*"; FAIL=1; }
sh_() { adb shell "$@" | tr -d '\r'; }
state() { adb logcat -d -s LocalDNS:I | sed -n 's/.*durum=\([a-z]*\).*/\1/p' | tail -1; }
# Uzun çıktıda "grep -q" kullanma: eşleşmede erken çıkar, soldaki komut SIGPIPE alır ve pipefail bunu "yok" sayar
has() { grep -E "$1" >/dev/null; }
vpn_up() { sh_ dumpsys connectivity | has 'ni\{VPN CONNECTED|Transports: VPN'; }
vpn_down() { ! vpn_up; }
click_tile() { # panel açıkken sistem kutucuğu hizmete bağlar; kapalıyken tıklama boşa gidebilir
  adb shell cmd statusbar expand-settings; sleep 3
  adb shell cmd statusbar click-tile $TILE; sleep 1
  adb shell cmd statusbar collapse
}
on_state() { [ "$(state)" = "$1" ]; }
diag() {
  echo "--- teşhis ---"
  sh_ cmd statusbar check-support 2>&1 | head -3
  sh_ dumpsys activity services $PKG 2>&1 | grep -E "ServiceRecord|app=|isForeground" | head -10
  adb logcat -d | grep -iE "localdns|VpnService|TileService|ToggleTile" | tail -30
  echo "--------------"
}
wait_until() { # wait_until <saniye> <komut...>
  local n=$1; shift
  for _ in $(seq 1 "$n"); do
    "$@" && return 0
    if gone; then
      echo "::error::emülatörle bağlantı koptu (emülatör çöktü ya da yeniden başladı)"
      touch emu-crashed # CI bunu görünce bir kez baştan dener
      exit 1
    fi
    sleep 1
  done
  return 1
}
resolves() { reachable "$1"; } # emülatörde ping kullanılamıyor: ad çözülüp 443'e bağlanılabiliyor mu
reachable() { # TCP 443 bağlantısı (VPN açıkken motorun ağ yığınından geçer)
  sh_ "echo | toybox nc -w 6 $1 443 >/dev/null 2>&1; echo \$?" | tail -1 | grep -q '^0$'
}

say "Kurulum"
adb install -r -g "$APK" || { echo "::error::APK kurulamadı"; exit 1; }
adb shell appops set $PKG ACTIVATE_VPN allow   # VPN onayı (kullanıcının "Tamam" demesi yerine)
adb logcat -c
adb shell am start -W -n $PKG/$CLS.MainActivity >/dev/null
sleep 4
adb shell cmd statusbar add-tile $TILE
sleep 2
adb shell cmd statusbar collapse >/dev/null 2>&1 || true

say "Bağlantı yokken"
wait_until 60 resolves example.com || bad "emülatörün interneti yok (deneme ortamı)"
vpn_up && bad "bağlanmadan önce VPN ağı var"

say "Bağlan (kutucuk)"
click_tile
if ! wait_until 20 on_state on; then
  echo "::warning::kutucuk 20 saniyede bağlamadı (son durum: '$(state)'); uygulamanın kutucuk yolu doğrudan denenecek"
  diag
  # Kutucuğun açtığı yol: dışa kapalı ad + "connect" (yalnızca root kabuğu başlatabilir; google_apis emülatöründe var)
  adb root >/dev/null 2>&1; sleep 3
  adb shell am start -n $PKG/$CLS.ConnectFromTile --ez connect true >/dev/null
fi
if wait_until 40 on_state on; then say "durum: on"; else bad "bağlanmadı (son durum: '$(state)')"; diag; fi
wait_until 30 vpn_up || { bad "VPN ağı açılmadı"; sh_ dumpsys connectivity | grep -E 'NetworkAgentInfo|Transports:' | cut -c1-200 | tail -15; }

say "Bağlıyken"
for h in discord.com gateway.discord.gg cdn.discordapp.com www.wikipedia.org; do
  if wait_until 15 reachable $h; then echo "bağlanıldı: $h:443"; else bad "$h:443 bağlantısı kurulamadı"; fi
done
pid=$(sh_ pidof $PKG)
[ -n "$pid" ] || bad "uygulama süreci yok"

say "Kes (kutucuk)"
click_tile
if ! wait_until 20 on_state off; then
  bad "kutucuk 20 saniyede kesmedi (son durum: '$(state)'); uygulama durduruluyor"
  diag
  adb shell am force-stop $PKG
fi
wait_until 15 vpn_down || bad "kestikten sonra VPN ağı kaldı"
wait_until 15 resolves example.com || bad "kestikten sonra internet çalışmıyor"

say "Çökme denetimi"
if adb logcat -d -b crash | has "$PKG"; then
  adb logcat -d -b crash | tail -40
  bad "uygulama çöktü"
fi
say "Durum geçmişi"
[ "$(adb logcat -d -s LocalDNS:I | grep -c durum=on)" -ge 1 ] || bad "hiç bağlı duruma geçmedi"
adb logcat -d -s LocalDNS:I | tail -10

[ $FAIL = 0 ] && say "BAŞARILI" || say "BAŞARISIZ"
exit $FAIL
