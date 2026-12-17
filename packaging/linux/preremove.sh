#!/bin/sh
# .deb / .rpm kaldırılırken: çalışan LocalDNS kapatılır, sistemin DNS ayarı geri alınır, açılış servisi silinir.
# Güncellemede (yeni paket eskisinin üstüne kurulurken) hiçbir şeye dokunulmaz.
case "${1:-}" in
  upgrade | failed-upgrade | 1) exit 0 ;; # deb: "upgrade", rpm: kalan kopya sayısı 1
esac
if command -v pkill >/dev/null 2>&1 && pkill -TERM -x localdns 2>/dev/null; then
  sleep 2 # kapanırken ayarları kendisi geri alır
fi
/usr/bin/localdns -restore >/dev/null 2>&1 || true
if [ -f /etc/systemd/system/localdns.service ]; then
  systemctl disable --now localdns.service >/dev/null 2>&1 || true
  rm -f /etc/systemd/system/localdns.service
  systemctl daemon-reload >/dev/null 2>&1 || true
fi
rm -rf /var/lib/LocalDNS/system/app # açılış servisinin program kopyası
exit 0
