# Güvenlik / Security

## Açık bildirme

Bir güvenlik açığı bulduysanız lütfen herkese açık bir issue **açmayın**. Bunun yerine depo sayfasında
**Security › Report a vulnerability** ile özel olarak bildirin. Mümkün olan en kısa sürede yanıt verilir;
düzeltme yayımlandığında bildirene teşekkür edilir (isterse).

## LocalDNS yönetici iznini ne için kullanır (Windows)

- **DNS kuralları (NRPT):** Yalnızca seçili adresler için Windows'un kendi DNS kural tablosuna kayıt ekler,
  bağlantı kesilince siler. Komutlar PowerShell'e diske yazılmadan, ortam değişkeniyle verilir; kullanıcı
  klasörlerindeki PowerShell modülleri yüklenmez.
- **zapret (isteğe bağlı, varsayılan kapalı):** `winws.exe` ve WinDivert sürücüsünü çalıştırır.

Yönetici olarak çalıştırılan her şey yalnızca yöneticilerin yazabildiği yerlerden gelir:

| Ne | Nerede | Koruma |
|---|---|---|
| Sistem araçları (powershell, ipconfig, sc, taskkill) | `C:\Windows\System32` | Tam yol, PATH'e bakılmaz |
| zapret dosyaları | `C:\ProgramData\LocalDNS\zapret` | Yalnızca SYSTEM/Yöneticiler yazabilir; her başlatmada SHA-256 özetleri denetlenir, tanınmayan .exe/.dll/.sys varsa çalıştırılmaz |
| DNS yedekleri | `C:\ProgramData\LocalDNS` | Aynı izinler |
| zapret paketi | Yalnızca `https://github.com/` | GitHub'ın bildirdiği SHA-256 özetiyle karşılaştırılır |

Windows Defender istisnası (yalnızca kullanıcı isterse) sadece korumalı zapret klasörüne eklenir.
Eski sürümlerin `%LOCALAPPDATA%\LocalDNS\zapret` klasörü ve istisnası ilk açılışta otomatik kaldırılır.

Yerel arayüz yalnızca `127.0.0.1:8053` adresini dinler; `Host` başlığı denetlenir ve ayar değiştiren
istekler web sitelerinin gönderemeyeceği özel bir başlık ister.

## Android

- Uygulama ile ağ motoru arasındaki soket rastgele adlıdır ve iki taraf da karşısının aynı uygulama (aynı UID)
  olduğunu doğrular; başka uygulamalar VPN arayüzünü alamaz.
- VPN'i başlatan "bağlan" isteği yalnızca uygulamanın kendi hızlı ayar kutucuğundan (dışa kapalı) kabul edilir.
- Arayüz (WebView) yalnızca uygulamanın kendi sayfasını açar; başka adreslere gidilemez.
- Uygulama yalnızca kullanıcının seçtiği DNS sunucusuyla (varsayılan Cloudflare 1.1.1.1) ve güncelleme denetimi için GitHub ile konuşur; sunucusu, hesabı, istatistiği yoktur. DNS sunucularının sertifikası her bağlantıda sağlayıcının adına göre doğrulanır.

## English

Please report vulnerabilities privately via **Security › Report a vulnerability** on the repository page,
not in public issues. On Windows, everything LocalDNS runs elevated comes from admin-only locations
(System32 by absolute path; zapret in `C:\ProgramData\LocalDNS\zapret` with a protected ACL and SHA-256
manifest checked before every start). The PowerShell script is passed via the environment, never written to disk,
and `PSModulePath` is pinned to `$PSHOME\Modules`. On Android, the app↔engine socket checks peer UIDs on both
ends, the connect-intent is only honored from a non-exported alias, and the WebView cannot navigate away.
