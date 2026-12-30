# Güvenlik / Security

## Açık bildirme

Bir güvenlik açığı bulduysanız lütfen herkese açık bir issue **açmayın**. Bunun yerine depo sayfasında
**Security › Report a vulnerability** ile özel olarak bildirin. Mümkün olan en kısa sürede yanıt verilir;
düzeltme yayımlandığında bildirene teşekkür edilir (isterse).

## LocalDNS yönetici iznini ne için kullanır (Windows)

- **DNS kuralları (NRPT):** Yalnızca seçili adresler için Windows'un kendi DNS kural tablosuna kayıt ekler,
  bağlantı kesilince siler. Komutlar PowerShell'e diske yazılmadan, ortam değişkeniyle verilir; kullanıcı
  klasörlerindeki PowerShell modülleri yüklenmez.

LocalDNS sürücü kurmaz, başka bir program indirip çalıştırmaz.

**Normal mod (izinsiz):** Program `asInvoker` manifestiyle açılır ve izin gerekince kendisi ister (Windows'un izin
penceresi). Kullanıcı izin vermezse ya da "Açılışta yönetici izni isteme" açıksa yalnızca kullanıcının kendi proxy
ayarı (HKCU) değiştirilir; DNS kuralı yazılmaz, 443/80 dinleyicileri açılmaz. Bu modda yedekler
`%LOCALAPPDATA%\LocalDNS\system` altındadır. Proxy'yi kullanmayan programları gösterebilmek için Windows'un bağlantı
tablosuna bakılır (program adı, adres, port); trafiğin içeriği okunmaz, liste bilgisayardan çıkmaz. Açılışta başlatma kullanıcının "Başlangıç" kaydıyla (HKCU Run) yapılır.
Yönetici olarak çalışan LocalDNS o klasörden hiçbir program çalıştırmaz; yalnızca normal modda kalmış proxy yedeğini
(kullanıcının kendi proxy ayarı) okuyup geri yükler.

Yönetici olarak çalıştırılan her şey yalnızca yöneticilerin yazabildiği yerlerden gelir:

| Ne | Nerede | Koruma |
|---|---|---|
| Sistem araçları (powershell, ipconfig, sc, taskkill) | `C:\Windows\System32` | Tam yol, PATH'e bakılmaz |
| DNS yedekleri | `C:\ProgramData\LocalDNS` | Yalnızca SYSTEM/Yöneticiler yazabilir |
| Güncelleme | Yalnızca `https://github.com/` | Sürümün SHA-256 özetiyle karşılaştırılır |
| Kurulum (isteğe bağlı) | `C:\Program Files\LocalDNS` | Yalnızca Yöneticiler yazabilir; kaldırma kaydı HKLM'de |

**Kurulum ve kaldırma:** `LocalDNS-Setup.exe` (ya da Ayarlar › Bilgisayara kur) programı Program Files'a kopyalar,
Başlat menüsü kısayolu ve Ayarlar › Uygulamalar kaydı ekler. Kaldırırken DNS / proxy ayarları geri alınır, açılış görevi,
kısayol, kayıt, `C:\ProgramData\LocalDNS` ve `%LOCALAPPDATA%\LocalDNS` silinir.

**Son çare DNS:** Şifreli DNS sunucularının (DoH, DoT, IPv6 yolları, diğer sağlayıcılar) hiçbirine ulaşılamazsa internet
kesilmesin diye adlar geçici olarak sağlayıcının DNS'ine **şifresiz** sorulur; uygulama bunu uyarıyla söyler, bu cevaplar
önbelleğe yazılmaz ve şifreli DNS geri gelince kendiliğinden ona dönülür.

Eski sürümlerin kurduğu zapret (ses aşması) artık kullanılmaz: ilk açılışta çalışan `winws.exe` durdurulur,
klasörü ve Windows Defender istisnası otomatik kaldırılır.

## Yerel arayüz ve proxy (Windows, Linux, macOS)

- Arayüz yalnızca `127.0.0.1:8053` adresini dinler; `Host` başlığı denetlenir (DNS rebinding'e karşı).
- Ayarları okuyan ya da değiştiren her istek, her açılışta rastgele üretilen 256 bitlik bir **oturum anahtarı** ister.
  Anahtar yalnızca LocalDNS penceresine verilir: Tauri penceresine ortam değişkeniyle (komut satırında görünmez),
  tarayıcıya adresin `#k=` kısmıyla (sunucuya, kayıtlara ve Referer'a gitmez). Böylece web siteleri ve aynı
  bilgisayardaki yetkisiz programlar ya da başka kullanıcılar, yönetici olarak çalışan LocalDNS'in DNS sunucusunu
  değiştiremez, son ziyaret edilen siteleri okuyamaz. Linux / macOS'ta ikinci `sudo localdns` anahtarı yalnızca
  root'un okuyabildiği dosyadan alır.
- Linux / macOS'taki tepsi / menü çubuğu simgesi root olarak değil, `sudo`'yu çağıran kullanıcının yetkisiyle ayrı bir
  süreç olarak çalışır; motora yalnızca 127.0.0.1 üzerinden bağlanır. Anahtarı motordan standart girdiyle alır
  (komut satırına, ortam değişkenine ya da dosyaya yazılmaz).
- Arayüz başka bir sitenin çerçevesinde açılamaz (`X-Frame-Options: DENY`); pencere başka bir adrese gidemez.
- Tarayıcı proxy'si bu bilgisayarın kendi adreslerine (127.x, ::1, 0.0.0.0) ve bağlantı yerel adreslere
  (169.254.x, fe80::) bağlanmaz: adı 127.0.0.1'e çözülen bir site, proxy üzerinden yerel servislere ulaşamaz.
- Şifresiz trafik (http://, ws://) proxy üzerinden ev ağı adreslerine (192.168.x, 10.x, 172.16–31.x, 100.64/10,
  fc00::/7) gitmez: adını modemin adresine çözdüren bir site, modemin ya da ağdaki başka bir cihazın yönetim
  sayfasına istek atıp cevabını okuyamaz. Şifreli (HTTPS) bağlantılar etkilenmez.
- Linux / macOS'ta ayarlar, kayıtlar ve geçmiş yalnızca root'un okuyabildiği klasördedir (0700).
- Başka birinden gelen bir ayar dosyası özel bir DNS sunucusu içeriyorsa, içe aktarmadan önce adresi gösterilip onay istenir.

## Android

- Uygulama ile ağ motoru arasındaki soket rastgele adlıdır ve iki taraf da karşısının aynı uygulama (aynı UID)
  olduğunu doğrular; başka uygulamalar VPN arayüzünü alamaz.
- VPN'i başlatan "bağlan" isteği yalnızca uygulamanın kendi hızlı ayar kutucuğundan (dışa kapalı) kabul edilir.
- Arayüz (WebView) yalnızca uygulamanın kendi sayfasını açar; başka adreslere gidilemez.
- Uygulama yalnızca kullanıcının seçtiği DNS sunucusuyla (varsayılan Cloudflare 1.1.1.1) ve güncelleme denetimi için GitHub ile konuşur; sunucusu, hesabı, istatistiği yoktur. DNS sunucularının sertifikası her bağlantıda sağlayıcının adına göre doğrulanır.

## Bağımlılıklar ve denetimler

- Her değişiklikte ve haftada bir CI, Go bağımlılıklarını ve Go'nun kendisini `govulncheck` ile bilinen açıklara karşı
  tarar (Windows, Linux, macOS, Android için ayrı ayrı; yalnızca kodun gerçekten çağırdığı açıklı işlevler hata sayılır).
  Web sitesi bağımlılıkları `npm audit` ile denetlenir.
- Dependabot Go, Rust (Tauri penceresi), web sitesi ve GitHub Actions bağımlılıkları için haftalık güncelleme isteği açar;
  güncellemeler CI'dan (gerçek Windows'ta ve Android emülatöründe bağlan / kes denemeleri dahil) geçmeden birleştirilmez.
- Uygulama içi güncelleme her değişiklikte gerçek Windows'ta (x64 ve ARM64) uçtan uca denenir: eski sürüm yenisini indirir,
  bozuk dosyayı reddeder, doğrusunu kurar ve yeni sürümle açılır.

## Sürüm dosyalarını doğrulama

- Her sürümde `SHA256SUMS.txt` yayımlanır; uygulama içi güncelleme de GitHub'ın bildirdiği SHA-256 özetini denetler.
- Her dosyanın GitHub'ın imzaladığı bir **derleme kanıtı** (build provenance) vardır: dosyanın bu depodan, hangi commit'ten
  ve hangi iş akışında derlendiğini gösterir. Doğrulamak için:
  `gh attestation verify LocalDNS-Setup.exe --repo utkuince07/LocalDNS`
- Programlara giren bütün kütüphanelerin listesi (SBOM, SPDX biçiminde) `LocalDNS-sbom.spdx.json` olarak yayımlanır ve
  dosyalara aynı yolla bağlanır.

## English

The local UI/API (127.0.0.1 only, Host-checked) requires a random per-run session key for every request that reads or
changes state; the key reaches only the LocalDNS window (environment variable for the Tauri window, URL fragment for
the browser), so neither websites nor other local users/unprivileged processes can drive the elevated engine. The
browser proxy refuses loopback and link-local targets, and refuses home-network (private) targets for unencrypted traffic (DNS rebinding against routers). On Linux/macOS the data directory is 0700. If every encrypted DNS path fails, queries temporarily go unencrypted to the
provider's DNS (with a visible warning, not cached) until encrypted DNS is reachable again. The optional Windows
installer copies the program to `C:\Program Files\LocalDNS` (admin-only) and registers an uninstaller that restores
DNS/proxy settings and removes all LocalDNS data.

Dependencies are scanned with `govulncheck` (per OS) and `npm audit` on every change and weekly; Dependabot opens
weekly update PRs that must pass CI, including a real connect / disconnect test on Windows. The in-app update is
tested end to end on real Windows (x64 and ARM64) on every change, including rejection of a corrupted download.

Every release file has a build provenance attestation signed by GitHub (verify with
`gh attestation verify <file> --repo utkuince07/LocalDNS`) and an SPDX dependency list, `LocalDNS-sbom.spdx.json`.

Please report vulnerabilities privately via **Security › Report a vulnerability** on the repository page,
not in public issues. On Windows, everything LocalDNS runs elevated comes from admin-only locations
(System32 by absolute path; state in `C:\ProgramData\LocalDNS` with a protected ACL). LocalDNS installs
no drivers and runs no downloaded third-party programs; leftovers of the zapret voice bypass from older versions
are removed on first start. The PowerShell script is passed via the environment, never written to disk,
and `PSModulePath` is pinned to `$PSHOME\Modules`. On Android, the app↔engine socket checks peer UIDs on both
ends, the connect-intent is only honored from a non-exported alias, and the WebView cannot navigate away.
