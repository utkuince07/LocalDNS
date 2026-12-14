<p align="center">
  <img src="winres/icon.png" width="88" alt="">
</p>

<h1 align="center">LocalDNS</h1>

<p align="center">
  Türkiye'de Discord'u <b>VPN'siz</b> açan küçük bir uygulama: mesajlar, sesli sohbet ve görüntü.<br>
  Windows, Android, Linux ve macOS için. Hesap yok, sunucu yok; her şey kendi bilgisayarında ya da telefonunda çalışır.
</p>

<p align="center">
  <a href="../../releases/latest"><b>⬇ İndir (Windows · Android · Linux · macOS)</b></a> ·
  <a href="https://utkuince07.github.io/LocalDNS/">Web sitesi</a> ·
  <a href="#nasıl-çalışır">Nasıl çalışır</a> ·
  <a href="#sık-sorulanlar">SSS</a> ·
  <a href="#kaynaktan-derleme">Derleme</a>
</p>

<table align="center">
  <tr>
    <td align="center" valign="bottom">
      <img src="docs/screenshots/windows-app-v2.png" width="330" alt="LocalDNS Windows penceresi: bağlı, ses sunucusu gecikmesiyle"><br>
      <b>🖥️ Windows</b><br><sub>Bağlı</sub>
    </td>
    <td align="center" valign="bottom">
      <img src="docs/screenshots/android-app-v2.png" width="440" alt="LocalDNS Android: ana sayfa ve Loglar sekmesindeki son engellenenler ile sorun raporu"><br>
      <b>📱 Android</b><br><sub>Ana sayfa ve Loglar (son engellenenler)</sub>
    </td>
  </tr>
</table>

## İndir

| | Dosya | Gereksinim |
|---|---|---|
| **Windows** | [`LocalDNS.zip`](../../releases/latest/download/LocalDNS.zip) · ARM64 (Snapdragon): [`LocalDNS-arm64.zip`](../../releases/latest/download/LocalDNS-arm64.zip) | Windows 10 / 11, 64 bit |
| **Android** | [`LocalDNS.apk`](../../releases/latest/download/LocalDNS.apk) | Android 7.0 ve üstü (telefon, tablet, Android TV) |
| **Linux** | [`amd64`](../../releases/latest/download/LocalDNS-linux-amd64.tar.gz) · [`arm64`](../../releases/latest/download/LocalDNS-linux-arm64.tar.gz) | 64 bit, root (`sudo`) |
| **macOS** | [`Apple Silicon`](../../releases/latest/download/LocalDNS-macos-arm64.tar.gz) · [`Intel`](../../releases/latest/download/LocalDNS-macos-amd64.tar.gz) | macOS 11+, yönetici şifresi (`sudo`) |

Bütün sürümler ve değişiklikler: [Releases](../../releases). Dosyalar bu depodaki koddan GitHub Actions ile
otomatik derlenir; `SHA256SUMS.txt` ile doğrulayabilirsin.

## Ne yapar?

- **Tek düğme:** bağlanınca Discord (ses dahil) ve erişim engelli siteler birlikte açılır; mod seçmek gerekmez.
  Telefonda istersen ana sayfadaki **Seçtiğim uygulamalar** anahtarını açıp LocalDNS'i birkaç uygulamayla sınırlayabilirsin.
- **Güvenli DNS:** adresler sağlayıcının DNS'i yerine şifreli DNS (DoH) ile çözülür. Sunucuyu sen seçersin:
  Cloudflare (varsayılan), Google, Quad9, AdGuard ya da kendi DoH adresin; birden fazlası seçilirse aynı anda sorulur.
- **Yedek DNS yolları:** DoH engellenirse LocalDNS kendiliğinden DNS-over-TLS'e (853 portu) ve IPv6 adreslerine,
  o da olmazsa diğer güvenli DNS sağlayıcılarına geçer; çalışan yolu hatırlar, birkaç dakikada bir DoH'u yeniden dener.
- **16 dil:** Türkçe, English, Español, Deutsch, Français, Português, Italiano, Русский, العربية, 中文, 日本語, 한국어, हिन्दी, বাংলা, Bahasa Indonesia, Tiếng Việt.
- **Bölünmüş bağlantı:** HTTPS bağlantısının ilk paketi parçalara ayrılarak gönderilir; böylece filtre hangi siteye
  bağlandığını okuyamaz. Her sunucu için işe yarayan yöntemi öğrenir ve hatırlar. DNS'i engelsiz görünüp adına
  bakılarak kesilen siteler (ör. video sunucuları) de baştan bölünerek açılır.
- **Ses:** Discord ses sunucuları güvenli DNS ile bulunur ve ses doğrudan gider; ses ve oyun paketlerine hiç
  dokunulmaz, ek bir sürücü ya da program kurulmaz.
- **Reklam engelleyici (isteğe bağlı):** bağlıyken reklam ve izleme adreslerini DNS'te keser; tarayıcıda ve
  uygulamalarda, tüm platformlarda çalışır. Normal ya da Güçlü liste seçilir, açılmayan siteler izin verilenlere
  eklenir. YouTube video reklamları gibi içerikle aynı adresten gelen reklamları kesemez.
- **Zararlı site koruması (isteğe bağlı):** bilinen dolandırıcılık, oltalama (sahte banka / giriş sayfası) ve virüs
  dağıtan sitelere bağlanmadan keser. Reklam engelleyiciden ayrı bir anahtardır.
- **DNS hız ölçümü:** Ayarlar'daki **Hızı ölç** her sunucunun cevap süresini gösterir; **Otomatik seç** açıksa her
  bağlanışta en hızlı iki sunucu kullanılır.
- **Açılışta başlatma (isteğe bağlı, varsayılan kapalı):** Windows açılınca tepside başlar; Android'de uygulama açılınca bağlanır.
  Anahtar kapalıysa LocalDNS'i her zamanki gibi elle açarsın.
- **Bağlantı uyarıları:** bağlantı koparsa ve geri gelirse bildirim gösterir; Windows'ta DNS kuralı başka bir program
  tarafından silinirse, Android'de motor durursa LocalDNS kendiliğinden yeniden kurar.
- **Engellenene tek dokunuşla izin:** Loglar'daki **Son engellenenler** listesinde reklam engelleyicinin ya da zararlı
  site korumasının kestiği adresler görünür; bozulan bir site için **İzin ver**'e basınca yeniden bağlanmadan açılır.
- **Sorun bildir:** Loglar › Sorun raporu › **GitHub'da bildir**, tarayıcıda bu depoda yeni bir hata kaydı açar; sürüm,
  sistem, ayarların özeti ve son kayıtlar hazır doldurulur, sen ne olduğunu yazıp gönderirsin (GitHub hesabı gerekir).
  **Sorun raporunu kopyala** aynı raporu panoya kopyalar. Ziyaret ettiğin siteler, izin verdiğin siteler ve özel DNS
  adresin rapora girmez. Uygulama açılmıyorsa: [hata bildir](../../issues/new?template=hata.yml).
- **Engelsiz sitelerde tam hız:** erişim engeli olmayan siteler (yayın, oyun, CDN) tünele sokulmaz; sağlayıcının
  doğruladığı en yakın sunucuya doğrudan gider. Android'de telefon içi ağ yığını büyük paketlerle (MTU 9000) çalışır;
  aynı hız için daha az işlemci ve pil harcar.
- **Anlık hız:** bağlıyken ana sayfada indirme / yükleme hızı küçük bir grafikle görünür.
- **Şeffaflık:** LocalDNS'in internete çıktığı her yer (DNS sağlayıcısı, sürüm denetimi, listeler…) ve hiç
  gönderilmeyenler [sitede](https://utkuince07.github.io/LocalDNS/#seffaflik) tek tek yazılı. Kullanım istatistiği,
  telemetri ya da hesap yoktur.
- **Yenilikler:** güncellemeden sonraki ilk açılışta o sürümde nelerin değiştiği bir kez gösterilir.
- **Linux ve macOS:** tek komutla (ya da Homebrew ile) kurulur, `sudo localdns` ile başlar, arayüz tarayıcıda açılır;
  sistemin DNS'ini yönlendirir, kesince eski haline getirir. Uygulama içi güncelleme ve açılışta başlatma Windows'taki
  gibi çalışır.
- **Ses gecikmesi:** Ses sunucusu kutucuğunda Discord ses sunucusuna gecikme ms olarak görünür.
- **Windows kısayol tuşu (isteğe bağlı, varsayılan kapalı):** **Ctrl+Alt+D** pencereyi açmadan bağlar ya da keser.
  Tepsi menüsünden de bağlanılır ya da kesilir.
- **Android'de canlı bildirim ve ağa göre bağlanma:** bağlıyken bildirim engellenen reklam sayısını gösterir,
  **Kes** düğmesiyle bildirimden kesilir. **Ağa göre bağlan** ile LocalDNS yalnızca Wi‑Fi'de ya da yalnızca mobil veride çalışır;
  öbür ağda duraklar, geri dönünce kendiliğinden açılır (Wi‑Fi adı okunmaz, konum izni gerekmez).
- **İstatistik:** son 7 günde engellenen reklam ve zararlı siteler, en çok engellenenler ve korunan bağlantılar.
  Sayılar yalnızca senin cihazında tutulur.
- **Açık tema ve İngilizce**, ayarları bir dosyaya kaydedip başka bir bilgisayara ya da telefona taşıma
  (Windows, Android, Linux ve macOS aynı dosyayı kullanır).
- **Discord sorun giderici:** ana sayfadaki **Discord açılmıyor mu?** düğmesi bağlantıyı, Discord uygulamasının LocalDNS'i
  kullanıp kullanmadığını, Discord'un sitesini, sohbet bağlantısını (gateway), resim sunucusunu (CDN) ve ses sunucusunu
  sırayla dener; sorunun nerede olduğunu ve ne yapman gerektiğini tek cümleyle söyler.
- **Yöntemleri hatırlar:** hangi sitede hangi bölme yönteminin çalıştığı ve adına bakılarak engellenen siteler cihazda
  (`ogrenilen.json`) saklanır; uygulama yeniden açılınca siteler yöntem aramadan açılır. Bir hafta kullanılmayan bilgi
  unutulur; **Onarım** hepsini sıfırlar. Dosyada yalnızca site aileleri (ör. `discord.com`) ve yöntem adları vardır.
- **Android TV:** aynı APK TV'de de çalışır; TV başlatıcısında görünür, kumandanın yön tuşlarıyla gezilir, geri tuşu
  açık pencereyi kapatır.
- **Windows on ARM:** Snapdragon işlemcili dizüstüler için ayrı ARM64 sürümü (`LocalDNS-arm64.zip`).
- **Modern görünüm:** ana ekran bağlantı durumuna göre renk alır (bağlıyken vurgu rengi, bağlanırken turuncu bir
  halka döner); **Vurgu rengi** seçilebilir (Android 12+'da varsayılan olarak duvar kâğıdından gelir, Material You);
  Windows 11'de pencere arkası **Mica** ile yarı saydamdır. Ayarlar **Bağlantı / Koruma / Uygulama** diye gruplanır ve
  **arama kutusuyla** süzülür; eski sürüm notları katlanır. Loglar bir zaman çizelgesidir, **Başarılı / Uyarılar / Bilgi**
  süzgeçleri vardır. Kısa bildirimler (dışa aktarma, kopyalama, onarım) ekranın altında belirir; Android'de düğmeler
  hafifçe titreşir. İlk açılışta üç adımlık kısa bir tanıtım gösterilir. Bunların hepsi CSS ile yapılır; ek kütüphane
  yoktur, bellek kullanımı değişmez.
- **Kapatınca her şey geri alınır.** Kurulum yok; Windows'ta tek bir `.exe`.

<p align="center">
  <a href="https://utkuince07.github.io/LocalDNS/"><img src="docs/screenshots/site-cam.png" width="820" alt="LocalDNS web sitesi: ilk paketin sağlayıcı filtresinden geçişini gösteren sahne"></a><br>
  <sub>Nasıl çalıştığını adım adım anlatan tanıtım sitesi: <a href="https://utkuince07.github.io/LocalDNS/">utkuince07.github.io/LocalDNS</a></sub>
</p>

## Kullanım

### Windows

1. `LocalDNS.zip`'i indir, sağ tıkla › **Tümünü ayıkla**.
2. `LocalDNS.exe`'yi aç, yönetici iznine **Evet** de.
3. Güç düğmesine bas. Discord'u ya da tarayıcıyı tamamen kapatıp yeniden aç.

Windows'ta tek mod var: **Discord + Web**. Discord (ses dahil) ve erişim engelli siteler birlikte açılır: adresler
güvenli DNS'ten çözülür, engelli siteler kendiliğinden algılanıp tünelden geçer. Yönetici izni ister.


**Ayarlar › Başlangıç ve uyarılar**'daki **Windows açılınca başlat** açıksa LocalDNS oturum açınca pencere açmadan
tepside başlar; **Açılınca bağlan** açıksa son seçtiğin modla kendiliğinden bağlanır. İkisi de varsayılan olarak
kapalıdır.

Pencereyi kapatınca LocalDNS saatin yanındaki **sistem tepsisine** iner, bağlantı sürer. Tamamen kapatmak için
tepsi simgesine sağ tıkla › **Çıkış**. Ayrıntılar: [docs/OKUBENI.txt](docs/OKUBENI.txt)

**Güncelleme:** LocalDNS kendiliğinden hiçbir şey indirmez. Ayarlar › **Güncelleme** › **Güncellemeleri denetle**'ye
basınca yalnızca kullandığından yeni sürümler yenilikleriyle gösterilir. **Bu sürümü kur** düğmesi onu GitHub'dan
indirir, doğrular, kurar ve LocalDNS'i yeniden açar (eski sürümlere geçilmez). Silip yeniden kurmak gerekmez.
Sağ üstteki yuvarlak ışık yeni sürüm varsa **turuncu**, en son sürümü kullanıyorsan **yeşil** yanar; ona tıklamak
doğrudan güncelleme bölümünü açar.

### Android

1. `LocalDNS.apk`'yı telefona indir ve aç ("bilinmeyen uygulamalar" izni sorulursa ver).
2. Düğmeye dokun, Android'in **VPN onayına** "Tamam" de.
3. Discord'u son kullanılanlardan tamamen kapatıp yeniden aç.

Bağlanınca Discord ve tarayıcı dahil bütün uygulamalar LocalDNS'ten geçer. Yalnızca birkaç uygulama geçsin
istersen (ör. bir tarayıcı ve Discord; bankacılık gibi diğerleri hiç etkilenmesin) ana sayfadaki **Seçtiğim
uygulamalar** anahtarını aç ve uygulamaları seç (Ayarlar'da da var).

**Ayarlar** sekmesinde DNS sunucusu, reklam engelleyici, zararlı site koruması, tema ve dil bulunur. **Uygulama
açılınca bağlan** varsayılan olarak kapalıdır; kapalıyken uygulamadan elle bağlanırsın.
Android'in **Her zaman açık VPN** ayarı da desteklenir. Bağlantı beklenmedik biçimde koparsa LocalDNS bildirim
gösterir ve kendiliğinden yeniden bağlanmayı dener. Telefonun **Özel DNS** ayarı açıkken de (ör. `dns.adguard.com`)
çalışır; o durumda reklam engelleyici ve zararlı site koruması devre dışı kalır, uygulama bunu ana sayfada söyler.

**Güncelleme:** Yardım › **Güncellemeleri denetle** (ya da sağ üstteki ışık turuncuysa ona dokun) › **Bu sürümü kur**.
Yeni sürüm uygulamanın içinde indirilir, doğrulanır ve kurulur; tarayıcıya ya da İndirilenler'e dosya inmez. Android
ilk seferde LocalDNS'in kendini güncellemesine bir kez izin vermeni ve kurulumu onaylamanı ister. Bağlıysan yeni sürüm
kurulunca bağlantı kendiliğinden yeniden kurulur. Uygulama kapalıyken de günde birkaç kez yeni sürüme bakılır;
yeni sürüm çıkınca telefona **bildirim** gelir, dokununca Güncelleme bölümü açılır (Ayarlar › **Güncelleme
bildirimleri**'nden kapatılabilir; kendiliğinden hiçbir şey indirilmez).

Sekmeler arasında üstteki düğmelerle ya da ekranı sağa sola kaydırarak geçebilirsin. Bir site açılmıyorsa
**Loglar › Site testi**'ne adresini yaz: engelin DNS'te mi, site adında mı yoksa IP'de mi olduğunu söyler.

> Android bu izni "VPN" olarak adlandırır, ama LocalDNS trafiği hiçbir sunucuya göndermez: telefon içinde çalışan
> yerel bir yönlendirmedir. Bildirim panelindeki **LocalDNS** kutucuğuyla ya da ana ekrana ekleyeceğin **LocalDNS
> widget'ıyla** tek dokunuşla açıp kapatabilirsin.
> Ayrıntılar: [docs/OKUBENI-Android.txt](docs/OKUBENI-Android.txt)

### Linux

```bash
curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh | sh
```

```bash
sudo localdns
```

Betik en son sürümü indirir, SHA-256 özetini doğrular ve `/usr/local/bin/localdns` olarak kurar (elle kurmak
istersen: `tar xzf LocalDNS-linux-amd64.tar.gz && cd LocalDNS && sudo ./localdns`). Homebrew de olur:
`brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS && brew install localdns`.

Arayüz tarayıcıda açılır (açılmazsa `http://127.0.0.1:8053`); ortadaki düğmeye bas. Bağlanınca sistemin DNS'i
LocalDNS'e yönlendirilir: systemd-resolved varsa `/run` altına geçici bir ayar dosyası yazılır, yoksa
`/etc/resolv.conf` yedeklenip değiştirilir. Kesince ya da Ctrl+C ile kapatınca eski hali geri gelir; beklenmedik
kapanmadan sonra `sudo localdns -restore` da geri alır. Windows'taki gibi **uygulama içi güncelleme** (Ayarlar ›
Güncelleme) ve Ayarlar › **Bilgisayar açılınca başlat** (systemd servisi) vardır.
Ayrıntılar: [docs/OKUBENI-Linux.txt](docs/OKUBENI-Linux.txt)

### macOS

```bash
curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh | sh
```

```bash
sudo localdns
```

Betik Apple Silicon / Intel'i kendisi seçer. Homebrew ile:
`brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS && brew install localdns`. Arayüz tarayıcıda açılır; düğmeye basınca açık ağ
hizmetlerinin (Wi-Fi, Ethernet) DNS'i 127.0.0.1 yapılır, kesince eski değerler geri konur (`sudo ./localdns -restore`
da geri alır). Dosyayı tarayıcıyla indirdiysen macOS'un engelini bir kez kaldır: klasörde
`xattr -dr com.apple.quarantine .` (betikle ya da Homebrew ile kurunca gerekmez). Uygulama içi güncelleme ve
**Bilgisayar açılınca başlat** (launchd) macOS'ta da var.
Ayrıntılar: [docs/OKUBENI-macOS.txt](docs/OKUBENI-macOS.txt)

**Güncellemeden sonra** ilk açılışta (Windows, Android) o sürümün yenilikleri küçük bir pencerede bir kez gösterilir.
Bağlıyken ana sayfada **anlık indirme / yükleme hızı** küçük bir grafikle görünür.

## Nasıl çalışır

```
Discord ──► LocalDNS (kendi cihazında)
              ├─ DNS sorusu ──────► şifreli DNS (seçtiğin sunucu)   → DNS engeli aşılır
              ├─ HTTPS bağlantısı ─► ilk paket bölünerek gönderilir → SNI filtresi adı okuyamaz
              └─ ses (UDP) ────────► doğrudan                        → ses paketlerine dokunulmaz
```

- **Windows:** tek bir NRPT kuralı (`.`) bütün DNS sorgularını LocalDNS'e verir. Discord adresleri yerel bir 443
  dinleyicisine gelir ve oradan bölünerek gerçek sunucuya gider. Diğer her ad hem güvenli DNS'e hem sağlayıcının
  DNS'ine sorulur; sağlayıcı adı bulamaz ya da farklı (engel sayfası) adres verirse ad engelli sayılır ve Discord
  adresleri gibi yerel 443/80 dinleyicisinden bölünerek açılır. Engelsiz adlara gerçek adres döner. Ayrıca tarayıcıya bir proxy betiği (PAC) verilir.
- **Engelsiz siteler hızlı kalır:** video ve büyük siteler CDN'lerden gelir; güvenli DNS çoğu zaman yurt dışındaki,
  sağlayıcının DNS'i ise yakındaki sunucuyu verir. Adresler farklı çıkınca sağlayıcının sunucusunun o site için geçerli
  bir TLS sertifikası sunup sunmadığına bakılır: sunuyorsa site engelli sayılmaz ve **yakındaki sunucu** kullanılır
  (engel sayfaları sitenin sertifikasını gösteremez). Engelsiz sitelere bağlantı önce olduğu gibi açılır; DPI keserse
  bölme yöntemlerine geçilir. Android'de engelsiz sitelerin QUIC (UDP) trafiği de doğrudan geçer.
  DNS kuralları ve proxy ayarı doğrudan Windows'a yazılır (PowerShell başlatılmaz), bu yüzden bağlanma ve kesme anında olur;
  kuralın gerçekten çalıştığı her bağlanışta denetlenir.
- **Bölme yöntemleri:** TLS kaydını bölme, TCP'den bölme, sıra bozma (TTL), SNI'yı bayt bayt bölme ve "acil veri"
  (TCP OOB: sunucunun attığı ama DPI'ın atmadığı fazladan bir bayt). Yöntemler kademeli yarışla denenir: biri kısa
  sürede cevap vermezse sıradaki paralel başlar, ilk cevap veren kazanır ve o site için hatırlanır. Düz `http://`
  isteklerinde `Host` başlığı gizlenip bölünür.
- **Android:** `VpnService` ile telefonda yerel bir arayüz açılır; paketler aynı uygulamadaki Go motoruna verilir.
  Motor, [gVisor](https://gvisor.dev) ağ yığınıyla bunları bağlantılara çevirir ve Windows sürümüyle **aynı kodu**
  (DNS, bölme yöntemleri, engel algılama) kullanır. Telefonun Wi‑Fi / mobil veri DNS'i motora verilir, ağ değişince güncellenir.

## Sık sorulanlar

<details><summary><b>Discord uygulamasında ses "RTC Bağlanıyor"da kalıyor</b></summary>

Önce Discord'u tamamen kapatıp yeniden aç ve LocalDNS'in bağlı olduğundan emin ol. Ses sunucuları güvenli DNS ile
bulunur ve ses doğrudan gider. Discord'da "Hizmet Kalitesi Yüksek Paket Önceliği"ni kapatmak da yardımcı olur. Android'de
Ayarlar › Ağ › **Özel DNS** "Kapalı" ya da "Otomatik" olmalı.
</details>

<details><summary><b>Bağlıyım ama engelli bir site açılmıyor</b></summary>

- Tarayıcıyı **tamamen** kapatıp yeniden açın (sistem tepsisinde de açık kalmasın).
- Tarayıcının kendi VPN'i (ör. Opera VPN) ya da proxy eklentisi açıksa kapatın.
- Tarayıcının kendi **güvenli DNS / DNS-over-HTTPS** ayarını kapatın (Opera: Ayarlar › Gizlilik ve güvenlik ›
  "Sistemin DNS ayarları yerine DNS-over-HTTPS kullan"). Açıkken tarayıcı LocalDNS'e sormaz.
- Ana sayfadaki **Tarayıcı** satırı "Proxy'yi kullanıyor" demeli; demiyorsa tarayıcı LocalDNS'in proxy ayarını
  almamıştır (genellikle tarayıcı VPN'i açıktır ya da tarayıcı yeniden başlatılmamıştır).
- **Ayarlar › Site testi**'ne (Android'de **Loglar › Site testi**) sitenin adresini yazın: sağlayıcının DNS'i, siteye bağlantı ve her bölme yöntemi
  tek tek denenir ve engelin türü söylenir. Sonuç Loglar'a da yazılır; sorun bildirirken oradan kopyalayın.
- Site testi "siteye bağlanılamıyor" diyorsa site IP adresinden engellenmiştir; bunu DNS ya da bölünmüş bağlantı aşamaz.
</details>

<details><summary><b>Bilgisayarımın ayarları değişiyor mu?</b></summary>

Bağlıyken bütün adresler için bir DNS kuralı eklenir ve tarayıcıya bir proxy betiği verilir; bunlar
bağlantıyı kesince, Çıkış'ta ya da Windows kapanırken kaldırılır.
Program çökerse bir sonraki açılışta kendisi temizler. İnternet bozulursa Ayarlar'daki **DNS'i onar** düğmesi var.
</details>

<details><summary><b>Verilerim bir yere gidiyor mu?</b></summary>

Hayır. LocalDNS'in sunucusu yok, hesap istemez, istatistik göndermez. Tek dış bağlantı DNS sorguları için
seçtiğin DNS sunucusudur (varsayılan Cloudflare 1.1.1.1) ve
reklam engelleyici ya da zararlı site koruması açıksa engel listelerinin GitHub'dan (haftada bir) indirilmesidir.
İstatistik sayfasındaki sayılar yalnızca senin cihazında tutulur.
</details>

<details><summary><b>Yönetici izni güvenli mi?</b></summary>

LocalDNS yönetici iznini yalnızca Windows'un DNS kurallarını yazmak için kullanır. Sürücü kurmaz, başka program
indirip çalıştırmaz; yönetici olarak çalıştırdığı her şey yalnızca yöneticilerin yazabildiği yerlerden gelir. Ayrıntılar ve güvenlik açığı bildirme: [SECURITY.md](SECURITY.md).
</details>

## Kaynaktan derleme

Gerekenler: [Go](https://go.dev) (sürüm `go.mod`'da); Tauri penceresi için [Rust](https://rustup.rs) ve Windows;
Android için ayrıca JDK 17+, `curl`, `unzip`, `zip`.

```bash
# Windows'ta: Tauri penceresini derle ve motora gömülmek üzere uiapp/ altına koy (isteğe bağlı)
(cd desktop && cargo build --release) && mkdir -p uiapp && cp desktop/target/release/LocalDNS-UI.exe uiapp/
./build.sh                # Windows: LocalDNS.exe (uiapp/ yoksa yerleşik WebView2 penceresiyle)
android/build.sh          # Android: LocalDNS.apk (ilk seferde Android araçlarını indirir)
go build -o localdns .    # Linux: localdns (sudo ./localdns; -dry ile sistem ayarına dokunmaz)
go test ./...             # motor testleri
cd web && npm ci && npm run dev   # tanıtım sitesi
```

Android anahtarı verilmezse `android/build.sh` kendine ait bir imza anahtarı oluşturur (git'e girmez).

### Klasörler

| Yol | İçerik |
|---|---|
| `*.go` | Motor: DNS (DoH + önbellek), DPI aşma yöntemleri, engel algılama, Android ağ yığını |
| `desktop/` | Windows penceresi ve sistem tepsisi (Rust + Tauri); `LocalDNS.exe`'nin içine gömülür |
| `ui.html` | Windows penceresinin arayüzü (motor sunar, Tauri penceresi gösterir) |
| `android/` | Android uygulaması (Java, Gradle'sız) |
| `web/` | Tanıtım sitesi (React + Vite), GitHub Pages'te yayınlanır |
| `docs/` | Kullanım notları, ekran görüntüleri |

## Teşekkürler

- [SpoofDPI](https://github.com/xvzc/SpoofDPI) (xvzc, Apache-2.0): SNI'yı bayt bayt bölme ve sıra bozma (TTL)
  yöntemleri buradan uyarlandı (`desync.go`).
- [ByeDPI](https://github.com/hufrea/byedpi) (hufrea, MIT): "acil veri" (OOB) yöntemi fikri.
- [Tauri](https://tauri.app) (MIT/Apache-2.0): Windows penceresi ve sistem tepsisi.
- [Hagezi DNS engel listeleri](https://github.com/hagezi/dns-blocklists) (GPL-3.0): reklam engelleyicinin ve zararlı
  site korumasının (Threat Intelligence Feeds) listeleri. Pakete dahil değildir; özellik açılınca indirilir.
- [gVisor](https://gvisor.dev) (Apache-2.0): Android'deki ağ yığını
- [go-webview2](https://github.com/jchv/go-webview2) (MIT): Windows penceresi

## Sorumluluk

LocalDNS, erişimi engellenen hizmetlere kişisel olarak ulaşmak için yazılmış açık kaynaklı bir araçtır. Kullanımın
bulunduğun yerin yasalarına uygunluğu kullanıcının sorumluluğundadır. Yazılım "olduğu gibi" sunulur; bkz. [LICENSE](LICENSE).

---

### English

**LocalDNS** restores access to Discord (text, voice, video) in Turkey without a VPN. It runs entirely on your own
Windows PC, Android phone, Linux machine or Mac (`sudo ./localdns`, UI in the browser): DNS for selected domains is resolved over DNS-over-HTTPS (user-selectable: Cloudflare, Google, Quad9, AdGuard or a custom URL; if DoH is blocked it falls back to DNS-over-TLS, IPv6 and the other providers automatically), the TLS ClientHello
is split so SNI-based DPI cannot read it (the working strategy is learned per domain), and voice traffic goes direct
(voice and game packets are never touched). On Android it uses a local `VpnService` + gVisor netstack and can be limited
to the Discord app only. Optional extras: ad blocker, malicious site protection, DNS speed test with automatic fastest-server
selection, start at login on Windows / connect when the app opens (off by default), disconnect alerts with automatic recovery, a local-only
statistics page, a Discord troubleshooter, remembered per-site methods across restarts, Android TV support, a native Windows ARM64 build, a live speed graph, a "what's new" note after updates, a "selected apps" mode on Android, light theme with a selectable accent color (Material You on Android 12+, Mica window backdrop on Windows 11), grouped and searchable settings, a filterable log timeline, a short first-run intro, a UI in 16 languages and settings export/import.
No servers, no accounts, no telemetry. MIT licensed.
