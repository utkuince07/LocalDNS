<p align="center">
  <a href="https://localdns.vercel.app/"><img src="docs/screenshots/banner-tr.png" width="100%" alt="LocalDNS: Discord'a ve engelli sitelere VPN'siz bağlan"></a>
</p>

<h1 align="center">LocalDNS</h1>

<p align="center">
  Türkiye'de Discord'u ve erişim engelli siteleri <b>VPN'siz</b> açan küçük bir uygulama.<br>
  Windows · Android · Linux · macOS. Hesap yok, sunucu yok: her şey kendi cihazında çalışır.
</p>

<p align="center">
  <a href="../../releases/latest"><b>⬇ İndir</b></a> ·
  <a href="https://localdns.vercel.app/">Web sitesi</a> ·
  <a href="https://localdns.vercel.app/#video">Tanıtım videosu</a> ·
  <a href="#özellikler">Özellikler</a> ·
  <a href="#kurulum">Kurulum</a> ·
  <a href="#nasıl-çalışır">Nasıl çalışır</a> ·
  <a href="#sık-sorulanlar">SSS</a> ·
  <a href="README.en.md"><b>English</b></a>
</p>

<table align="center">
  <tr>
    <td align="center" valign="bottom">
      <img src="docs/screenshots/windows-demo.gif" width="330" alt="LocalDNS Windows penceresi: güç düğmesine basınca bağlanıyor, durum kutuları görünüyor"><br>
      <b>🖥️ Windows</b>
    </td>
    <td align="center" valign="bottom">
      <img src="docs/screenshots/android-app-v2.png" width="440" alt="LocalDNS Android: ana sayfa ve Loglar sekmesi"><br>
      <b>📱 Android</b>
    </td>
  </tr>
</table>

## İndir

| | Dosya | Gereksinim |
|---|---|---|
| 🖥️ **Windows** | Kurulum: [`LocalDNS-Setup.exe`](../../releases/latest/download/LocalDNS-Setup.exe) · ARM64 (Snapdragon): [`LocalDNS-Setup-arm64.exe`](../../releases/latest/download/LocalDNS-Setup-arm64.exe) | Windows 10 / 11, 64 bit |
| 📱 **Android** | [`LocalDNS.apk`](../../releases/latest/download/LocalDNS.apk) | Android 7.0+ (telefon, tablet, Android TV) |
| 🐧 **Linux** | [`LocalDNS-linux.run`](../../releases/latest/download/LocalDNS-linux.run) (tek dosya: x86_64 ve ARM64) | 64 bit, `sudo` |
| 🍎 **macOS** | [`LocalDNS-macos.tar.gz`](../../releases/latest/download/LocalDNS-macos.tar.gz) (tek dosya: Apple Silicon ve Intel) | macOS 11+, `sudo` |

Homebrew ile (macOS, Linux): `brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS && brew install localdns`.
Dosyalar bu depodaki koddan GitHub Actions ile derlenir; `SHA256SUMS.txt` ile doğrulayabilirsin. Her dosyanın GitHub'ın imzaladığı
derleme kanıtı ve bağımlılık listesi (`LocalDNS-sbom.spdx.json`) vardır: `gh attestation verify LocalDNS-Setup.exe --repo utkuince07/LocalDNS`.
Bütün sürümler: [Releases](../../releases).

## Özellikler

| | |
|---|---|
| ⚡ **Tek düğme**<br>Discord (ses dahil) ve engelli siteler birlikte açılır; mod seçmek yok. | 🔒 **Güvenli DNS**<br>Adresler şifreli DNS (DoH) ile çözülür: Cloudflare, Google, Quad9, AdGuard ya da kendi adresin. |
| ✂️ **Bölünmüş bağlantı**<br>HTTPS'in ilk paketi bölünür, filtre siteyi okuyamaz. Çalışan yöntem her site için hatırlanır. | 🎧 **Ses doğrudan gider**<br>Ses ve oyun paketlerine dokunulmaz, sürücü kurulmaz; gecikme ana sayfada görünür. |
| 🛡️ **Reklam ve zararlı site engeli**<br>İsteğe bağlı; tarayıcıda ve uygulamalarda çalışır, bozulan siteye tek dokunuşla izin. | 🩺 **Discord sorun giderici**<br>"Discord açılmıyor mu?" adresleri ve ses sunucusunu dener; bulduğu sorunu çoğu zaman tek düğmeyle düzeltir. |
| 🔄 **Uygulama içi güncelleme**<br>Yeni sürüm doğrulanıp kurulur; kendiliğinden hiçbir şey indirilmez. | 🎨 **Modern görünüm**<br>Koyu / açık tema, renk paletinden vurgu rengi, renkli görev çubuğu simgesi (Windows), Mica (Windows 11), Material You (Android 12+), 16 dil. |
| 📊 **İstatistik**<br>Engellenen reklamlar, tünelden açılan siteler; sayılar yalnızca cihazında. | 📺 **Android TV**<br>Aynı APK TV'de çalışır; kumandayla gezilir. Android'de seçtiğin uygulamalarla da sınırlanır. |
| 🔓 **Yönetici izni şart değil**<br>Windows'ta izin vermezsen normal modda çalışır: tarayıcılar ve Discord açılır. | 🪶 **Hafif**<br>Windows'ta arka planda yaklaşık 55–60 MB bellek; kapatınca bütün ayarlar geri alınır. |

<details><summary><b>Bütün özellikler</b></summary>

- **Yedek DNS yolları:** DoH engellenirse DNS-over-TLS'e (853), IPv6'ya ve diğer sağlayıcılara geçer; birkaç dakikada bir DoH'u yeniden dener.
  Şifreli DNS'in hiçbiri cevap vermezse internet kesilmesin diye **son çare** olarak sağlayıcının DNS'ine geçer ve bunu uyarıyla
  söyler (bu sırada engelli siteler açılmaz); şifreli DNS geri gelince kendiliğinden döner.
- **Engel algılama:** sağlayıcının DNS'i ile güvenli DNS karşılaştırılır; engelli siteler kendiliğinden tünelden açılır.
  DNS'i temiz görünüp adına (SNI) bakılarak kesilen siteler (ör. video sunucuları) de öğrenilir ve baştan bölünür.
- **Yöntemleri ağa göre hatırlar:** çalışan yöntemler ve SNI engelleri cihazda (`ogrenilen.json`) saklanır; yeniden açılınca
  siteler ilk denemede açılır. Her ağ (ev Wi‑Fi'ı, mobil veri, iş yeri) ayrı tutulur: sağlayıcı değişince o ağda öğrenilenler
  kullanılır. Bir hafta kullanılmayan bilgi unutulur, **Onarım** sıfırlar.
- **Engelsiz sitelerde tam hız:** engeli olmayan siteler tünele sokulmaz, en yakın sunucuya doğrudan gider.
- **Site testi:** açılmayan bir sitenin engelinin DNS'te mi, adında mı, IP'de mi olduğunu söyler; çözüm tek düğmeyle uygulanabiliyorsa (bağlan, en hızlı DNS sunucusu, yöntemleri baştan dene, tarayıcının güvenli DNS ayarı) düğmesini gösterir.
- **DNS hız ölçümü:** her sunucunun cevap süresi; **Otomatik seç** ile her bağlanışta en hızlı iki sunucu.
- **Açılışta başlat / açılınca bağlan** (varsayılan kapalı), **bağlantı uyarıları** ve kendiliğinden yeniden bağlanma.
- **Windows:** sistem tepsisi, isteğe bağlı **Ctrl+Alt+D** kısayolu, ARM64 sürümü.
- **Linux / macOS:** tepsi / menü çubuğu simgesi (bağlan / kes, arayüzü aç, çıkış).
- **Android:** hızlı ayar kutucuğu (Android 13+'te Ayarlar'dan tek dokunuşla eklenir), ana ekran widget'ı, canlı bildirim, **ağa göre bağlan** (yalnızca Wi‑Fi / mobil veri),
  Her zaman açık VPN, **Seçtiğim uygulamalar**, Özel DNS açıkken de çalışma.
- **Sorun raporu:** tek tuşla GitHub'da hata kaydı ya da panoya kopyalama; ziyaret ettiğin siteler rapora girmez.
- **Ayarları taşı:** ayarlar bir dosyaya kaydedilir; bütün platformlar aynı dosyayı kullanır.
- **Arayüz:** ayarlarda arama ve gruplar, süzülebilen log zaman çizelgesi, anlık hız grafiği, güncelleme sonrası
  yenilikler, ilk açılış tanıtımı. Animasyonlar CSS ile; ek kütüphane yok.
- **Şeffaflık:** internete çıkılan her yer [sitede](https://localdns.vercel.app/#seffaflik) tek tek yazılı. Telemetri yok.
- **Kapatınca her şey geri alınır.**

</details>

## Kurulum

| | Adımlar |
|---|---|
| 🖥️ **Windows** | `LocalDNS-Setup.exe`'yi aç, yönetici iznine **Evet** de, kurulumu onayla → güç düğmesine bas → Discord'u ve tarayıcıyı tamamen kapatıp aç. |
| 📱 **Android** | APK'yı aç ve kur → düğmeye dokun, **VPN onayına** "Tamam" de → Discord'u son kullanılanlardan kapatıp aç. |
| 🐧🍎 **Linux / macOS** | `curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh \| sh` → `sudo localdns` → arayüz tarayıcıda açılır. |

> Android bu izne "VPN" der, ama trafik hiçbir sunucuya gitmez: telefon içinde çalışan yerel bir yönlendirmedir.

<details><summary><b>Windows ayrıntıları</b></summary>

- **Kurulum:** `LocalDNS-Setup.exe` programı `Program Files\LocalDNS`'e kopyalar, Başlat menüsüne ekler ve **Ayarlar › Uygulamalar**'a
  kaydeder; oradan kaldırılır (DNS / proxy ayarları geri alınır, LocalDNS klasörleri silinir).
- Pencereyi kapatınca LocalDNS **sistem tepsisine** iner, bağlantı sürer. Tamamen kapatmak: tepsi simgesine sağ tık › **Çıkış**.
- Ayarlar › **Başlangıç ve uyarılar**: **Windows açılınca başlat** (tepside, pencere açmadan) ve **Açılınca bağlan**; ikisi de varsayılan kapalı.
- **Güncelleme:** sağ üstteki ışık yeni sürüm varsa turuncu, değilse yeşil yanar. Ayarlar › Güncelleme › **Bu sürümü kur**
  dosyayı GitHub'dan indirir, doğrular, kurar ve yeniden açar. Kendiliğinden hiçbir şey indirilmez.
- İnternet bozulursa Ayarlar › **DNS'i onar**. Ayrıntılar: [docs/OKUBENI.txt](docs/OKUBENI.txt)

</details>

<details><summary><b>Android ayrıntıları</b></summary>

- Bağlıyken bütün uygulamalar LocalDNS'ten geçer; **Seçtiğim uygulamalar** ile birkaç uygulamaya sınırlayabilirsin (bankacılık gibi diğerleri hiç etkilenmez).
- Bildirim panelindeki **LocalDNS** kutucuğu ve ana ekran **widget'ı** ile tek dokunuşla aç / kapat.
- **Her zaman açık VPN** desteklenir; bağlantı koparsa bildirim gelir ve kendiliğinden yeniden bağlanır.
- **Pil dostu:** ekran kapalıyken bildirim güncellenmez, ölçüm yapılmaz, bağlantı denetimi ağa ayrıca sorgu göndermez;
  bekleyen bağlantılar radyoyu uyandırmaz. Telefon arka planda boşuna uyanmaz.
- Telefonun **Özel DNS** ayarı açıkken de çalışır; o durumda reklam engelleyici ve zararlı site koruması devre dışı kalır.
- **Güncelleme:** yeni sürüm çıkınca bildirim gelir; **Bu sürümü kur** uygulamanın içinde indirip kurar.
- **Android TV:** APK'yı bir dosya yöneticisiyle kur; TV başlatıcısında görünür, kumandanın yön tuşlarıyla gezilir.
- Ayrıntılar: [docs/OKUBENI-Android.txt](docs/OKUBENI-Android.txt)

</details>

<details><summary><b>Linux ve macOS ayrıntıları</b></summary>

- Betik en son sürümü indirir, SHA-256 özetini doğrular ve `/usr/local/bin/localdns` olarak kurar.
- **Tek dosya:** Linux'ta `LocalDNS-linux.run` Windows'taki .exe gibidir: indirip klasöründe `sudo sh LocalDNS-linux.run` yazman yeter
  (her dağıtımda; x86_64 ve ARM64 programları içindedir, işlemciye uyanı açılır). macOS'ta `LocalDNS-macos.tar.gz` içindeki program
  Apple Silicon ve Intel'de çalışır: `tar xzf LocalDNS-macos.tar.gz && cd LocalDNS && sudo ./localdns`.
  Arayüzü kapattıysan yeniden açmak için aynı komutu yaz. Linux'ta ilk açılıştan sonra uygulama menüsünde **LocalDNS**
  kısayolu da çıkar (yönetici şifresini sorar); kaldırmak için `sudo localdns -remove-menu`.
- 2.0.44 ve öncesinden geçiş: Linux ve macOS'ta dosya adları değişti (eskiden işlemciye göre ayrı dosyalar ve .deb / .rpm vardı).
  Bu yüzden eski sürüm kendini güncelleyemez; yeni dosyayı bir kez elle indir. .deb / .rpm ile kurduysan önce
  `sudo apt remove localdns` / `sudo dnf remove localdns`.
- **Tepsi / menü çubuğu simgesi:** LocalDNS açıkken saatin yanında görünür: bağlan / kes, arayüzü aç, çıkış. Linux'ta KDE, Cinnamon,
  XFCE, MATE ve Budgie'de doğrudan, GNOME'da AppIndicator eklentisiyle görünür. İstemezsen `sudo localdns -no-tray`.
- **Linux:** systemd-resolved varsa `/run` altına geçici bir ayar yazılır, yoksa `/etc/resolv.conf` yedeklenip değiştirilir.
- **macOS:** açık ağ hizmetlerinin (Wi‑Fi, Ethernet) DNS'i 127.0.0.1 yapılır. Tarayıcıyla indirdiysen klasörde bir kez
  `xattr -dr com.apple.quarantine .` de (betik ya da Homebrew ile gerekmez).
- Kesince eski ayar geri gelir; beklenmedik kapanmadan sonra `sudo localdns -restore`.
- Uygulama içi güncelleme ve **Bilgisayar açılınca başlat** (systemd / launchd) var.
- Ayrıntılar: [docs/OKUBENI-Linux.txt](docs/OKUBENI-Linux.txt) · [docs/OKUBENI-macOS.txt](docs/OKUBENI-macOS.txt)

</details>

## Nasıl çalışır

```
Discord / tarayıcı ──► LocalDNS (kendi cihazında)
                        ├─ DNS sorusu ──────► şifreli DNS (seçtiğin sunucu)   → DNS engeli aşılır
                        ├─ HTTPS bağlantısı ─► ilk paket bölünerek gönderilir → SNI filtresi adı okuyamaz
                        └─ ses (UDP) ────────► doğrudan                        → ses paketlerine dokunulmaz
```

<p align="center">
  <a href="https://localdns.vercel.app/"><img src="docs/screenshots/site-tr.png" width="860" alt="LocalDNS web sitesi: mavi giriş alanı, indirme düğmeleri ve denenebilen uygulama penceresi; sağda telefon görünümü"></a><br>
  <sub>Web sitesi: <a href="https://localdns.vercel.app/">localdns.vercel.app</a>. İndirmeler, denenebilen uygulama penceresi, engelin nasıl aşıldığını gösteren animasyon ve site içi arama (Ctrl+K). Telefona uyumlu, Türkçe / English, açık ve koyu tema.</sub>
</p>

**Neyle yapıldı**

| Parça | Dil / araç |
|---|---|
| Motor (DNS, engel aşma) | Go; her cihazda aynı kod |
| Windows penceresi ve tepsi | Rust + [Tauri](https://tauri.app); arayüzü Windows'un WebView2'si çizer |
| Arayüz | HTML, CSS, JavaScript (`ui.html`; Linux ve macOS'ta tarayıcıda) |
| Android | Java + aynı Go motoru ([gVisor](https://gvisor.dev) ağ yığını) |
| Web sitesi | React + Vite |

Windows'ta arka planda yaklaşık 55–60 MB bellek kullanır (motor tek başına 7–12 MB); bu ölçüm her değişiklikte
GitHub'da gerçek bir Windows makinesinde yapılır.

<details><summary><b>Teknik ayrıntılar</b></summary>

- **Windows:** tek bir NRPT kuralı (`.`) bütün DNS sorgularını LocalDNS'e verir. Discord adresleri yerel bir 443
  dinleyicisine gelir ve oradan bölünerek gerçek sunucuya gider. Diğer her ad hem güvenli DNS'e hem sağlayıcının
  DNS'ine sorulur; sağlayıcı adı bulamaz ya da farklı (engel sayfası) adres verirse ad engelli sayılır ve yerel
  dinleyiciden bölünerek açılır. Tarayıcıya ayrıca bir proxy betiği (PAC) verilir. DNS kuralı ve proxy ayarı doğrudan
  Windows'a yazılır (PowerShell yok), her bağlanışta kuralın çalıştığı denetlenir.
  Her değişiklikte CI gerçek bir Windows makinesinde bağlanıp keser ve geride hiçbir ayar kalmadığını denetler; Android'de
  de emülatörde hızlı ayar kutucuğuyla bağlanıp Discord'a ve sitelere ulaşıldığını, kesince VPN'in kapandığını denetler.
- **Engelsiz siteler hızlı kalır:** adresler farklı çıkınca sağlayıcının sunucusunun o site için geçerli bir TLS
  sertifikası sunup sunmadığına bakılır; sunuyorsa site engelli sayılmaz ve yakındaki sunucu kullanılır.
- **Bölme yöntemleri:** TLS kaydını bölme, TCP'den bölme, sıra bozma (TTL), SNI'yı bayt bayt bölme ve "acil veri"
  (TCP OOB). Yöntemler kademeli yarışla denenir; ilk cevap veren kazanır ve o site için hatırlanır. Düz `http://`
  isteklerinde `Host` başlığı gizlenip bölünür.
- **Android:** `VpnService` ile yerel bir arayüz açılır; paketler [gVisor](https://gvisor.dev) ağ yığınıyla aynı Go
  motoruna verilir (DNS, bölme yöntemleri ve engel algılama Windows'takiyle aynı kod). Engelsiz sitelerin QUIC trafiği doğrudan geçer.

</details>

## Sık sorulanlar

<details><summary><b>Discord açılmıyor ya da ses "RTC Bağlanıyor"da kalıyor</b></summary>

Ana sayfadaki **Discord açılmıyor mu?** düğmesine bas: sorun giderici sorunun nerede olduğunu söyler ve çoğu zaman tek düğmeyle düzeltir (bağlanır,
Discord'u yeniden başlatır, en hızlı DNS sunucusunu seçer, yöntemleri baştan dener ya da tarayıcının güvenli DNS
ayar sayfasını gösterir; telefonda ağ ayarlarını ya da Discord'un uygulama sayfasını açar). Genelde
Discord'u tamamen kapatıp (tepsiden de) yeniden açmak yeter. Discord'da "Hizmet Kalitesi Yüksek Paket Önceliği"ni
kapatmak da yardımcı olur. Android'de Ayarlar › Ağ › **Özel DNS** "Kapalı" ya da "Otomatik" olmalı.
</details>

<details><summary><b>Bilgisayarı yavaşlatır mı? Ne kadar bellek kullanır?</b></summary>

Hafiftir. Windows'ta bağlıyken ve pencere kapalıyken (tepside beklerken) toplam yaklaşık **60 MB** bellek kullanır; bunun
10 MB kadarı bağlantıyı yapan motordur. Pencere açıkken arayüz daha fazla kullanır, kapatınca yeniden azaltılır. Ölçüm her
değişiklikte CI'da otomatik yapılır (`.github/workflows/ci.yml`, "Bellek ölçümü"). Oyunlara ve sese dokunmaz.
</details>

<details><summary><b>Bağlıyım ama engelli bir site açılmıyor</b></summary>

- Tarayıcıyı **tamamen** kapatıp yeniden aç (tepside de açık kalmasın).
- Tarayıcının kendi VPN'i (ör. Opera VPN) ya da proxy eklentisi açıksa kapat.
- Tarayıcının **güvenli DNS / DNS-over-HTTPS** ayarını kapat; açıkken tarayıcı LocalDNS'e sormaz. LocalDNS bunu Chrome, Edge,
  Brave, Opera, Vivaldi, Yandex ve Firefox'ta kendisi algılar; ana sayfada hangi tarayıcıda açık olduğunu ve ayar sayfasının adresini gösterir.
- Ana sayfadaki **Tarayıcı** satırı "Proxy'yi kullanıyor" demeli.
- **Site testi**'ne adresi yaz: engelin türü söylenir. "Siteye bağlanılamıyor" diyorsa site IP adresinden engellenmiştir;
  bunu DNS ya da bölünmüş bağlantı aşamaz.
</details>

<details><summary><b>Bilgisayarımın ayarları değişiyor mu?</b></summary>

Bağlıyken bir DNS kuralı eklenir ve tarayıcıya bir proxy betiği verilir; bağlantıyı kesince, Çıkış'ta ya da Windows
kapanırken kaldırılır. Program çökerse bir sonraki açılışta kendisi temizler. İnternet bozulursa **DNS'i onar** düğmesi var.
</details>

<details><summary><b>Verilerim bir yere gidiyor mu?</b></summary>

Hayır. LocalDNS'in sunucusu yok, hesap istemez, istatistik göndermez. Dış bağlantılar: DNS sorguları için seçtiğin
DNS sunucusu (varsayılan Cloudflare), yeni sürüm denetimi ve açtıysan reklam / zararlı site listelerinin haftalık
indirilmesi. Ayrıntılı liste: [Şeffaflık](https://localdns.vercel.app/#seffaflik).
</details>

<details><summary><b>Yönetici izni güvenli mi?</b></summary>

Yönetici izni yalnızca Windows'un DNS kurallarını yazmak için kullanılır. Sürücü kurulmaz, başka program indirilip
çalıştırılmaz. Ayrıntılar ve güvenlik açığı bildirme: [SECURITY.md](SECURITY.md).
</details>

<details><summary><b>Yönetici izni vermeden kullanabilir miyim? (Normal mod)</b></summary>

Evet. Açılışta Windows izin sorduğunda **Hayır** dersen ya da Ayarlar › "Açılışta yönetici izni isteme"yi açarsan
LocalDNS **normal modda** çalışır: yalnızca Windows'un proxy ayarı kullanılır (bunun için izin gerekmez). Tarayıcılar ve
Discord uygulaması çalışır; proxy ayarını kullanmayan programlar (bazı oyunlar ve başlatıcılar) için **Tam mod** gerekir.
Ana sayfadaki "Proxy'yi kullanmayanlar" satırı hangi programların böyle olduğunu gösterir; biri sağlayıcının engel
sayfasına düşerse LocalDNS seni uyarır. **Tam moda geç** düğmesi LocalDNS'i yönetici izniyle yeniden açar. Normal modda kurulum ve güncelleme
(Program Files'a yazdığı için) yine izin ister.
</details>

Burada cevabını bulamadığın bir soru ya da bir fikrin varsa [**soru kaydı aç**](../../issues/new?template=soru.yml); bir şey bozuksa
[hata kaydı aç](../../issues/new/choose). Hangi sağlayıcıda neyin işe yaradığını paylaşmak başkalarına da yardımcı olur.

## Geliştirme

<details><summary><b>Kaynaktan derleme ve klasörler</b></summary>

Gerekenler: [Go](https://go.dev) (sürüm `go.mod`'da); Tauri penceresi için [Rust](https://rustup.rs) ve Windows;
Android için ayrıca JDK 17+, `curl`, `unzip`, `zip`.

```bash
# Windows'ta: Tauri penceresini derle ve motora gömülmek üzere uiapp/ altına koy (isteğe bağlı)
(cd desktop && cargo build --release) && mkdir -p uiapp && cp desktop/target/release/LocalDNS-UI.exe uiapp/
./build.sh                # Windows: LocalDNS.exe (WIN_ARCH=arm64 ile ARM64)
android/build.sh          # Android: LocalDNS.apk (ilk seferde Android araçlarını indirir)
go build -o localdns .    # Linux / macOS: localdns (-dry ile sistem ayarına dokunmaz)
go test ./...             # motor testleri
go test -tags e2e -run E2E -v .   # Windows, yönetici: gerçek bağlan / kes denemesi
E2E_X86=1 android/build.sh && android/e2e.sh LocalDNS.apk   # Android emülatörü (adb): bağlan / kes denemesi
cd web && npm ci && npm run dev   # tanıtım sitesi
cd web && npm run lint && npm test   # site: ESLint + Stylelint denetimi, birim testleri (Vitest)
```

| Yol | İçerik |
|---|---|
| `*.go` | Motor: DNS (DoH + önbellek), DPI aşma yöntemleri, engel algılama, Android ağ yığını |
| `desktop/` | Windows penceresi ve sistem tepsisi (Rust + Tauri); `LocalDNS.exe`'nin içine gömülür |
| `ui.html` | Masaüstü arayüzü (Windows penceresi; Linux / macOS'ta tarayıcıda) |
| `android/` | Android uygulaması (Java, Gradle'sız) |
| `web/` | Tanıtım sitesi (React + Vite), [localdns.vercel.app](https://localdns.vercel.app) adresinde (Vercel) yayınlanır |
| `packaging/` | Homebrew, winget, Linux tek dosyası (`mkrun.go`), macOS evrensel programı (`fatmacho.go`), F-Droid ve kod imzası notları |
| `docs/` | Kullanım notları, ekran görüntüleri |
| `scripts/screenshots/` | README ekran görüntülerini ve Windows GIF'ini uygulamadan yeniden üretir; her sürümden sonra Actions çalıştırır |

Android imza anahtarı verilmezse `android/build.sh` kendine ait bir anahtar oluşturur (git'e girmez).

</details>

## Kod imzalama politikası

> **Durum:** SignPath Foundation'a başvuruldu. Kabul edilene kadar Windows dosyaları imzasız yayımlanır; imzalı ilk sürümle
> bu not kaldırılır.

Windows sürümleri için ücretsiz kod imzalama [SignPath.io](https://about.signpath.io) tarafından, sertifika
[SignPath Foundation](https://signpath.org) tarafından sağlanır.

- **İmzalanan dosyalar:** yalnızca bu depodaki koddan GitHub Actions ile derlenen `LocalDNS.exe` (x64, ARM64) ve
  aynı dosyanın kurulum adıyla kopyası `LocalDNS-Setup.exe`. Elle derlenmiş ya da başka kaynaktan gelen dosya imzalanmaz.
  Her sürümde `SHA256SUMS.txt` yayımlanır.
- **Ekip ve görevler:**
  - Katkıda bulunanlar ve gözden geçirenler (committers, reviewers): [@utkuince07](https://github.com/utkuince07)
  - Sürüm onaylayanlar (approvers): [@utkuince07](https://github.com/utkuince07)
  - Dışarıdan gelen her değişiklik birleştirilmeden önce gözden geçirilir; her imza isteği elle onaylanır.
- **Gizlilik:** Bu program, kullanıcı ya da onu kuran / çalıştıran kişi özellikle istemedikçe başka sistemlere bilgi
  göndermez. Çalışması için yaptığı bağlantılar: seçilen şifreli DNS sunucusu (adres çözümü), internet sağlayıcısının DNS'i
  (engel algılama; şifreli DNS'e ulaşılamazsa uyarıyla son çare), açılan siteler ve Discord (doğrudan), GitHub'da yeni sürüm
  denetimi, yalnızca açılırsa reklam / zararlı site listelerinin indirilmesi. Telemetri, kullanım istatistiği ve çökme raporu
  yoktur. Tam liste: [Şeffaflık](https://localdns.vercel.app/#seffaflik).

## Teşekkürler

[SpoofDPI](https://github.com/xvzc/SpoofDPI) (SNI bölme ve TTL yöntemleri, Apache-2.0) ·
[ByeDPI](https://github.com/hufrea/byedpi) ("acil veri" fikri, MIT) ·
[Tauri](https://tauri.app) (pencere ve tepsi) ·
[gVisor](https://gvisor.dev) (Android ağ yığını) ·
[go-webview2](https://github.com/jchv/go-webview2) ·
[Hagezi DNS engel listeleri](https://github.com/hagezi/dns-blocklists) (GPL-3.0; pakete dahil değil, özellik açılınca indirilir)

## Sorumluluk

LocalDNS, erişimi engellenen hizmetlere kişisel olarak ulaşmak için yazılmış açık kaynaklı bir araçtır. Kullanımın
bulunduğun yerin yasalarına uygunluğu kullanıcının sorumluluğundadır. Yazılım "olduğu gibi" sunulur; bkz. [LICENSE](LICENSE). Arayüzdeki Inter yazı tipi SIL Open Font License 1.1 ile dağıtılır; bkz. [third_party/inter/OFL.txt](third_party/inter/OFL.txt).

---

## English

**LocalDNS** opens Discord (text, voice, video) and blocked websites in Turkey **without a VPN**. It runs entirely on
your own Windows PC, Android phone / TV, Linux machine or Mac. No servers, no accounts, no telemetry. MIT licensed.

👉 **Full English documentation with screenshots: [README.en.md](README.en.md)** · Website: [localdns.vercel.app](https://localdns.vercel.app/) (Türkçe / English)

### Code signing policy

> **Status:** applied to SignPath Foundation. Until accepted, Windows binaries are published unsigned; this note will be
> removed with the first signed release.

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

- **What is signed:** only `LocalDNS.exe` (x64, ARM64) built by GitHub Actions from this repository, and its copy
  published as `LocalDNS-Setup.exe`. Nothing built locally or taken from elsewhere is signed. `SHA256SUMS.txt` is published
  with every release.
- **Team roles:** committers and reviewers: [@utkuince07](https://github.com/utkuince07); approvers:
  [@utkuince07](https://github.com/utkuince07). External contributions are reviewed before merging; every signing request
  is approved manually.
- **Privacy policy:** This program will not transfer any information to other networked systems unless specifically
  requested by the user or the person installing or operating it. To do its job it connects to: the chosen encrypted DNS
  server (name resolution), the internet provider's DNS (block detection; last-resort fallback with a warning when no
  encrypted DNS is reachable), the sites and Discord servers you open (directly), GitHub for update checks, and, only if
  enabled, ad / malicious-site list downloads. No telemetry, usage statistics or crash reports. Full list:
  [Transparency](https://localdns.vercel.app/#seffaflik).
