# Paketler

| Paket | Durum | Nasıl güncellenir |
|---|---|---|
| Kurulum betiği (`install.sh`) | hazır | Her zaman en son sürümü kurar |
| Homebrew (`Formula/localdns.rb`) | hazır | Sürüm iş akışı her sürümde formülü yazıp `main`'e işler |
| winget (`packaging/winget/<sürüm>/`, x64 ve ARM64) | ilk gönderim elle | Bildirimler her sürümde yazılır; `WINGET_TOKEN` sırrı varsa iş akışı winget-pkgs'e kendisi gönderir |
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

## Windows kod imzası (SignPath Foundation, ücretsiz)

İmzasız `LocalDNS.exe` indirilince Windows "Windows kişisel bilgisayarınızı korudu" (SmartScreen) uyarısı gösterir ve
bazı antivirüsler yanlış alarm verir. [SignPath Foundation](https://signpath.org/) MIT gibi açık kaynak lisanslı
projelere kod imzalama sertifikasını ücretsiz verir; anahtar SignPath'in donanımında (HSM) kalır, kimse indiremez.
Sürüm iş akışı hazır: aşağıdakiler eklenince `LocalDNS.exe` (x64 ve ARM64) paketlenmeden önce imzalanır; eklenmezse
eskisi gibi imzasız yayımlanır.

1. <https://signpath.org/apply> adresinden başvurun (depo adresi, lisans, proje açıklaması). Kabul birkaç gün sürebilir.
2. Kabul edilince SignPath'te:
   - **Project** oluşturun (ör. slug: `LocalDNS`), **Trusted Build System** olarak *GitHub.com*'u bağlayın.
   - **Artifact configuration** olarak şunu kullanın (iş akışı iki exe'yi tek bir GitHub artifact'ında gönderir):

     ```xml
     <?xml version="1.0" encoding="utf-8"?>
     <artifact-configuration xmlns="http://signpath.io/artifact-configuration/v1">
       <zip-file>
         <pe-file path="win-x64/LocalDNS.exe"><authenticode-sign /></pe-file>
         <pe-file path="win-arm64/LocalDNS.exe"><authenticode-sign /></pe-file>
       </zip-file>
     </artifact-configuration>
     ```
   - **Signing policy** oluşturun (ör. slug: `release-signing`) ve bir CI kullanıcısı için API anahtarı alın.
3. GitHub'da depo › Settings › Secrets and variables › Actions:
   - **Secrets**: `SIGNPATH_API_TOKEN`
   - **Variables**: `SIGNPATH_ORGANIZATION_ID`, `SIGNPATH_PROJECT_SLUG` (ör. `LocalDNS`), `SIGNPATH_POLICY_SLUG` (ör. `release-signing`)
4. Sonraki sürüm etiketinde imza kendiliğinden yapılır; SignPath'te isteği onaylamanız gerekebilir (politikaya göre).
   SignPath Foundation'ın istediği "kod imzalama politikası" README'de hazır ([Kod imzalama politikası](../README.md#kod-imzalama-politikası));
   kabul edilince oradaki "Durum" notunu kaldırın, kabul e-postası başka bir metin isterse onu ekleyin.

Uygulama içi güncelleme imzalı dosyada da aynı çalışır: güncelleme GitHub'ın SHA-256 özetiyle doğrulanır ve özet
imzalı kurulum dosyasından hesaplanır.

## SignPath olmazsa: diğer imza seçenekleri

| Seçenek | Kimler alabilir | Ücret (yaklaşık) | CI'da otomatik imza |
|---|---|---|---|
| **SignPath Foundation** (yukarıda) | Açık kaynak projeler, her ülke | Ücretsiz | Var (iş akışı hazır) |
| **Certum Open Source Code Signing** | Bireysel açık kaynak geliştiriciler, her ülke (Türkiye dahil) | Mağazada ~69 € (sertifika) ile ~359 € (kart okuyuculu set) arası; bulut (SimplySign) sürümü de var. Güncel fiyatı shop.certum.eu’dan kontrol et | Zor: imza her seferinde telefondaki SimplySign kodunu ister, elle imzalamak gerekir |
| **Azure Artifact Signing** (eski adı Trusted Signing) | Bireyler yalnızca ABD ve Kanada'dan; şirketler ABD, Kanada, AB, Birleşik Krallık | ~9,99 $/ay | Var |
| **Ticari OV sertifika** (SSL.com, Sectigo vb.) | Herkes (kimlik doğrulamasıyla) | ~100–250 $/yıl, donanım anahtar ya da bulut imza ücreti ayrı | SSL.com eSigner ile var |

Türkiye'den bireysel başvuruda en uygun sıra: **1) SignPath Foundation** (ücretsiz), olmazsa **2) Certum Open Source**.
Certum sertifikasında adın "Open Source Developer, <Ad Soyad>" olarak görünür. Hiçbir sertifika SmartScreen uyarısını ilk
günden tamamen kaldırmaz (2024'ten beri EV sertifikalar da kaldırmıyor): uyarı imzalı dosya indirildikçe kazanılan itibarla
azalır, ama imzalı dosyada yayıncı adı görünür ve antivirüs yanlış alarmları belirgin biçimde azalır.

Certum ile imzalama (Windows'ta, sürüm başına bir kez, elle):

```powershell
# SimplySign Desktop açık ve giriş yapılmış olmalı
signtool sign /n "Open Source Developer" /fd sha256 /tr http://time.certum.pl /td sha256 LocalDNS.exe
```

Elle imzalanan exe'ler için `LocalDNS-Setup*.exe`, `LocalDNS*.zip` ve `SHA256SUMS.txt` yeniden oluşturulup sürüme yüklenmelidir; uygulama içi güncelleme
özeti oradan okur.

## Microsoft Store (MSIX)

Store paketi Microsoft tarafından imzalanır; kod imzalama sertifikası gerekmez. `.github/workflows/store.yml` her
sürümden sonra o sürümün Windows dosyalarından `LocalDNS_<sürüm>.msixbundle` üretir (Actions > Microsoft Store paketi >
son çalışma > Artifacts). Paket tanımı `packaging/msix/AppxManifest.xml`, üretim betiği `packaging/msix/build.ps1`.

Program Store paketinden çalıştığını kendisi anlar (`msix_windows.go`): güncellemeyi Store yapar, uygulamanın kendi
güncelleyicisi, "Bilgisayara kur" ve açılışta başlatma kapanır.

1. [Partner Center](https://partner.microsoft.com/dashboard)'da geliştirici hesabı aç, "LocalDNS" adını ayır.
2. Ürün yönetimi > Ürün kimliği sayfasındaki üç değeri depoya değişken (Variables) olarak ekle:
   `STORE_IDENTITY_NAME`, `STORE_PUBLISHER`, `STORE_PUBLISHER_NAME`. Sonra iş akışını yeniden çalıştır.
3. Gönderimde paketi yükle. Özel izinler (restricted capabilities) için gerekçe:
   *LocalDNS bir DNS ve ağ aracıdır. Windows'un DNS kurallarını (NRPT, HKLM) ve tarayıcı proxy ayarını yazmak ve 53.
   bağlantı noktasını dinlemek için yönetici izni (allowElevation) ve sanallaştırılmamış kayıt defteri
   (unvirtualizedResources) gerekir; runFullTrust masaüstü uygulaması olduğu içindir. Bağlantı kesilince bütün
   ayarlar geri alınır.*
4. Gizlilik politikası adresi: https://localdns.vercel.app/gizlilik.html

Değişkenler eklenmeden üretilen paket deneme kimliğiyle gelir. Store'a yüklenemez ama Geliştirici Modu açık bir
bilgisayarda `layout-x64` klasöründe `powershell -ExecutionPolicy Bypass -File ..\Dene.ps1` ile denenebilir.
