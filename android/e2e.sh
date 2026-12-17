#!/usr/bin/env bash
# Android uçtan uca deneme (emülatörde, CI): APK'yı kurar, hızlı ayar kutucuğuyla bağlanır, VPN arayüzünün açıldığını,
# adların çözüldüğünü ve sitelere bağlanılabildiğini denetler, bağlantıyı keser ve her şeyin kapandığını doğrular.
# Kullanım: android/e2e.sh LocalDNS.apk   (adb'ye bağlı bir cihaz ya da emülatör gerekir)
set -uo pipefail
APK=${1:-LocalDNS.apk}
PKG=com.localdns.app
TILE=$PKG/.ToggleTile
FAIL=0

say() { echo "== $*"; }
bad() { echo "::error::$*"; FAIL=1; }
sh_() { adb shell "$@" | tr -d '\r'; }
state() { adb logcat -d -s LocalDNS:I | sed -n 's/.*durum=\([a-z]*\).*/\1/p' | tail -1; }
tun_up() { sh_ ip -o link 2>/dev/null | grep -q ': tun'; }
wait_until() { # wait_until <saniye> <komut...>
  local n=$1; shift
  for _ in $(seq 1 "$n"); do "$@" && return 0; sleep 1; done
  return 1
}
resolves() { sh_ ping -c 1 -W 3 "$1" 2>&1 | grep -q "^PING $1 ("; }
reachable() { # TCP 443 bağlantısı (VPN açıkken motorun ağ yığınından geçer)
  sh_ "echo | toybox nc -w 6 $1 443 >/dev/null 2>&1; echo \$?" | tail -1 | grep -q '^0$'
}

say "Kurulum"
adb install -r -g "$APK" || { echo "::error::APK kurulamadı"; exit 1; }
adb shell appops set $PKG ACTIVATE_VPN allow   # VPN onayı (kullanıcının "Tamam" demesi yerine)
adb logcat -c
adb shell am start -W -n $PKG/.MainActivity >/dev/null
sleep 4
adb shell cmd statusbar add-tile $TILE
sleep 2
adb shell cmd statusbar collapse >/dev/null 2>&1 || true

say "Bağlantı yokken"
resolves example.com || bad "emülatörün interneti yok (deneme ortamı)"
tun_up && bad "bağlanmadan önce VPN arayüzü var"
NC=1; reachable example.com || { NC=0; echo "::warning::emülatörde nc ile bağlantı denenemiyor; TCP denetimi atlanacak"; }

say "Bağlan (kutucuk)"
adb shell cmd statusbar click-tile $TILE
if wait_until 40 bash -c '[ "$(adb logcat -d -s LocalDNS:I | sed -n "s/.*durum=\([a-z]*\).*/\1/p" | tail -1)" = on ]'; then
  say "durum: on"
else
  bad "40 saniyede bağlanmadı (son durum: $(state))"
fi
wait_until 10 tun_up || bad "VPN arayüzü (tun) açılmadı"
sh_ dumpsys connectivity | grep -m3 -i "VPN" || true

say "Bağlıyken"
for h in discord.com gateway.discord.gg example.com; do
  if wait_until 15 resolves $h; then echo "çözüldü: $h"; else bad "$h çözülemedi"; fi
done
for h in discord.com www.wikipedia.org; do
  [ $NC = 1 ] || break
  if wait_until 3 reachable $h; then echo "bağlanıldı: $h:443"; else bad "$h:443 bağlantısı kurulamadı"; fi
done
pid=$(sh_ pidof $PKG)
[ -n "$pid" ] || bad "uygulama süreci yok"

say "Kes (kutucuk)"
adb shell cmd statusbar click-tile $TILE
wait_until 20 bash -c '[ "$(adb logcat -d -s LocalDNS:I | sed -n "s/.*durum=\([a-z]*\).*/\1/p" | tail -1)" = off ]' || bad "kesilmedi (son durum: $(state))"
wait_until 10 bash -c '! adb shell ip -o link 2>/dev/null | grep -q ": tun"' || bad "kestikten sonra VPN arayüzü kaldı"
wait_until 15 resolves example.com || bad "kestikten sonra internet çalışmıyor"

say "Çökme denetimi"
if adb logcat -d -b crash | grep -q "$PKG"; then
  adb logcat -d -b crash | tail -40
  bad "uygulama çöktü"
fi
say "Durum geçmişi"
adb logcat -d -s LocalDNS:I | tail -10

[ $FAIL = 0 ] && say "BAŞARILI" || say "BAŞARISIZ"
exit $FAIL
