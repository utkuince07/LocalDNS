# Paketler

| Paket | Durum | Nasıl güncellenir |
|---|---|---|
| Kurulum betiği (`install.sh`) | hazır | Her zaman en son sürümü kurar |
| Homebrew (`Formula/localdns.rb`) | hazır | Sürüm iş akışı her sürümde formülü yazıp `main`'e işler |
| winget (`packaging/winget/<sürüm>/`) | ilk gönderim elle | Bildirimler her sürümde yazılır; `WINGET_TOKEN` sırrı varsa iş akışı winget-pkgs'e kendisi gönderir |
| F-Droid (`packaging/fdroid/`, `fastlane/`) | birleştirme isteği bekler | F-Droid sürüm etiketlerini kendisi izler |

## Homebrew

```bash
brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS
brew install localdns
```

## winget (ilk sürüm, bir kez)

1. Windows'ta: `winget install Microsoft.WingetCreate`
2. Depoyu indirip klasörde: `wingetcreate submit packaging\winget\<sürüm>` (GitHub ile giriş ister ve
   microsoft/winget-pkgs deposuna birleştirme isteği açar).
3. Kabul edilince `winget install utkuince07.LocalDNS` çalışır. Sonraki sürümler için GitHub'da
   `public_repo` izinli bir kişisel erişim anahtarını depo sırlarına `WINGET_TOKEN` adıyla ekleyin.

## F-Droid

1. gitlab.com/fdroid/fdroiddata deposunu çatallayın.
2. `packaging/fdroid/com.localdns.app.yml` dosyasını `metadata/com.localdns.app.yml` olarak ekleyin.
3. Birleştirme isteği açın. Açıklama, simge ve ekran görüntüleri `fastlane/metadata/android/` klasöründen
   okunur. F-Droid derlemesi `STORE=1` ile yapılır: uygulama içi güncelleme kapalıdır, APK'yı F-Droid imzalar.
