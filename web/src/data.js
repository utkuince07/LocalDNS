// Sitedeki bütün metinler: yalnızca uygulamanın gerçekten yaptıkları.
// Pages derlemesinde VITE_REPO=kullanıcı/depo verilir; indirmeler GitHub Releases'tan gelir.
const REPO = import.meta.env.VITE_REPO || '';
const REL = REPO ? `https://github.com/${REPO}/releases/latest/download/` : '';
export const APP = {
  // Sürüm adı Pages derlemesinde son GitHub sürümünden alınır
  version: (import.meta.env.VITE_VERSION || 'v2.0.16').replace(/^v/, ''),
  // Son sürümün yayın tarihi (Pages derlemesinde verilir); yoksa gösterilmez
  released: import.meta.env.VITE_DATE || '', os: 'Windows 10 ve 11 (64 bit)',
  file: REL + 'LocalDNS.zip', setup: REL + 'LocalDNS-Setup.exe', setupArm: REL + 'LocalDNS-Setup-arm64.exe', fileArm: REL + 'LocalDNS-arm64.zip', apk: REL + 'LocalDNS.apk', apkOs: 'Android 7.0 ve üstü',
  linux: REL + 'LocalDNS-linux-amd64.tar.gz', linuxArm: REL + 'LocalDNS-linux-arm64.tar.gz',
  mac: REL + 'LocalDNS-macos-arm64.tar.gz', macIntel: REL + 'LocalDNS-macos-amd64.tar.gz',
  github: REPO ? `https://github.com/${REPO}` : '',
  issue: REPO ? `https://github.com/${REPO}/issues/new?template=hata.yml` : '',
  discuss: REPO ? `https://github.com/${REPO}/discussions` : '',
};

// Ziyaretçinin cihazına göre indirilecek dosya: Android'de APK, Linux'ta tar.gz (ARM'de arm64), Windows'ta kurulum dosyası (LocalDNS-Setup.exe; zip Kurulum bölümünde).
// Mac'te Apple Silicon (arm64) dosyası; Intel için kurulum bölümünde ayrı bağlantı var. iPhone / iPad için
// sürüm yok: kurulum bölümüne gider.
export function myDownload(ua = typeof navigator !== 'undefined' ? navigator.userAgent : '') {
  const p = typeof navigator !== 'undefined' ? navigator.platform || '' : '';
  if (/Android/i.test(ua)) return { os: 'android', href: APP.apk, label: 'Android için indir', file: true };
  if (/iPhone|iPad|iPod/i.test(ua) || (/Macintosh/i.test(ua) && typeof navigator !== 'undefined' && navigator.maxTouchPoints > 1))
    return { os: 'ios', href: '#kurulum', label: 'Kurulum', file: false };
  if (/Macintosh|Mac OS X/i.test(ua)) return { os: 'mac', href: APP.mac, label: 'macOS için indir', file: true };
  if (/Linux|X11|CrOS/i.test(ua) && !/Windows/i.test(ua)) {
    const arm = /aarch64|arm64|armv8/i.test(ua + ' ' + p);
    return { os: 'linux', href: arm ? APP.linuxArm : APP.linux, label: 'Linux için indir', file: true };
  }
  return { os: 'windows', href: APP.setup, label: 'Windows için indir', file: true };
}

export const NAV = [
  { id: 'nasil', label: 'Nasıl çalışır' },
  { id: 'uygulama', label: 'Uygulama' },
  { id: 'ozellikler', label: 'Özellikler' },
  { id: 'seffaflik', label: 'Şeffaflık' },
  { id: 'kurulum', label: 'Kurulum' },
  { id: 'sss', label: 'SSS' },
];

export const MODES = [
  { id: 'discord', icon: 'head', name: 'Discord',
    lead: 'Discord uygulaması, tarayıcıda Discord ve sesli sohbet.',
    points: ['discord.com, discord.gg, discord.media ve diğer Discord adresleri', 'Ses doğrudan bağlanır; ses ve oyun paketlerine dokunulmaz'] },
  { id: 'web', icon: 'globe', name: 'Engelli siteler',
    lead: 'Erişim engeli konmuş sitelere tarayıcıdan girmek için.',
    points: ["Adresler sağlayıcının DNS'i yerine güvenli DNS'ten çözülür", 'Engelli siteler kendiliğinden algılanır ve tünelden açılır', 'Tarayıcının LocalDNS\'i kullanıp kullanmadığı ana sayfada görünür', 'IP adresinden engellenen siteleri açamaz'] },
];

// Bölme yöntemleri: uygulamadaki adlarıyla
export const STRATS = [
  { id: 'record', name: 'TLS kaydı bölme', text: 'ClientHello iki TLS kaydına ayrılır; ad ikisinin arasında kalır.' },
  { id: 'tcp', name: 'TCP bölme', text: 'Paket adın ortasından iki TCP parçasına bölünür.' },
  { id: 'disorder', name: 'Sıra bozma', text: 'İlk bayt TTL=1 ile yolda düşer, sonra yeniden gider; filtre parçaları karışık görür.' },
  { id: 'sni', name: 'SNI bayt bayt', text: 'Adın her harfi ayrı bir TCP parçası olur.' },
  { id: 'oob', name: 'Acil veri (OOB)', text: 'Fazladan bir bayt "acil veri" olarak eklenir: sunucu onu atar, filtre atmaz ve paketi tanıyamaz.' },
];

// Kademeli yarış örneği (ms): her satır bir deneme
export const RACE = [
  { name: 'TLS kaydı bölme', start: 0, end: 52, res: 'kesildi' },
  { name: 'TCP bölme', start: 52, end: 101, res: 'kesildi' },
  { name: 'Sıra bozma', start: 101, end: 230, res: 'durduruldu' },
  { name: 'Acil veri', start: 150, end: 212, res: 'ServerHello', win: true },
];

export const SITETEST = [
  ["Sağlayıcının DNS'i", '195.175.254.2', 'bad'],
  ['Güvenli DNS', '104.18.12.33', ''],
  ['Siteye bağlantı', 'bağlandı · 48 ms', 'ok'],
  ['TLS kaydı bölme', 'bağlantı kesildi', 'bad'],
  ['TCP bölme', 'bağlantı kesildi', 'bad'],
  ['Acil veri (ilk bayt)', 'açıldı · 61 ms', 'ok'],
  ['Acil veri (ad içinde)', 'açıldı · 63 ms', 'ok'],
  ['Yöntemsiz (doğrudan)', 'bağlantı kesildi', 'bad'],
];

export const VERDICTS = [
  { k: 'ok', t: 'Yalnızca DNS engeli', d: 'LocalDNS açar.' },
  { k: 'ok', t: 'Ada (SNI) bakan engel', d: 'Çalışan yöntemler listelenir; tünel onları kullanır.' },
  { k: 'bad', t: 'Hiçbir yöntem işe yaramadı', d: 'Sağlayıcının filtresi bu yöntemleri tanıyor.' },
  { k: 'bad', t: 'Siteye bağlanılamıyor', d: 'IP engeli. Bunu DNS ya da bölme aşamaz.' },
];


// Reklam engelleyici: uygulamadaki karttaki gibi
export const ADBLOCK = {
  points: [
    { k: 'ok', t: 'Tarayıcıda ve uygulamalarda', d: 'Reklam ve izleme adreslerinin bağlantısı DNS\'te kesilir; reklam hiç yüklenmez. Windows\'ta ve Android\'de.' },
    { k: 'ok', t: 'Normal ya da Güçlü liste', d: 'Normal ~174 bin adres, siteleri bozma ihtimali çok düşük. Güçlü ~235 bin adres; bazı siteleri de engelleyebilir.' },
    { k: 'ok', t: 'İzin verilen siteler', d: 'Açılmayan bir siteyi listeye yaz, alt adresleriyle birlikte engellenmez. Discord hiçbir zaman engellenmez.' },
    { k: 'ok', t: 'Zararlı site koruması', d: 'Ayrı bir anahtar: bilinen dolandırıcılık, oltalama (sahte banka / giriş sayfası) ve virüs dağıtan ~263 bin siteye bağlanmadan keser.' },
    { k: 'bad', t: 'Kesemedikleri', d: 'YouTube video reklamları ve Instagram akışındaki sponsorlu gönderiler gibi içerikle aynı adresten gelen reklamlar.' },
  ],
  rows: [['doubleclick.net', 'engellendi', 'bad'], ['googlesyndication.com', 'engellendi', 'bad'], ['discord.com', 'geçti', 'ok'], ['app-measurement.com', 'engellendi', 'bad']],
};

// Ayarlardaki diğer özellikler: hepsi isteğe bağlı, açılışta başlatma varsayılan olarak kapalı
export const FEAT_CATS = [
  { id: 'baglanti', label: 'Bağlantı' },
  { id: 'kullanim', label: 'Kullanım' },
  { id: 'araclar', label: 'Araçlar' },
  { id: 'platform', label: 'Platformlar' },
];

export const FEATURES = [
  { icon: 'power', cat: 'kullanim', title: 'Açılışta başlat', text: 'İstersen Windows açılınca tepside başlar, uygulama açılınca bağlanır. Anahtar varsayılan olarak kapalı: kapalıyken LocalDNS\'i sen açarsın.' },
  { icon: 'bolt', cat: 'baglanti', title: 'En hızlı DNS', text: '"Hızı ölç" her DNS sunucusunun cevap süresini gösterir. "Otomatik seç" açıksa her bağlanışta en hızlı iki sunucu kullanılır.' },
  { icon: 'shield', cat: 'baglanti', title: 'Bağlantı uyarıları', text: 'Bağlantı koparsa ve geri gelirse bildirim gösterir. DNS kuralı başka bir program tarafından silinirse ya da telefonda motor durursa kendiliğinden yeniden kurar.' },
  { icon: 'head', cat: 'baglanti', title: 'Ses doğrudan gider', text: 'Discord ses sunucuları güvenli DNS ile bulunur, ses doğrudan bağlanır. Ses ve oyun paketlerine dokunulmaz, sürücü kurulmaz; gecikme ana sayfada ms olarak görünür.' },
  { icon: 'check', cat: 'araclar', title: 'Tek dokunuşla izin', text: 'Loglar\'daki "Son engellenenler" listesi reklam engelleyicinin kestiği adresleri gösterir. Bozulan site için "İzin ver"e basarsın, yeniden bağlanmadan açılır.' },
  { icon: 'menu', cat: 'araclar', title: 'Sorun raporu', text: 'Tek tuşla sürüm, sistem, ayar özeti ve son kayıtlar panoya kopyalanır. Ziyaret ettiğin siteler, izin verdiğin siteler ve özel DNS adresin rapora girmez.' },
  { icon: 'pc', cat: 'kullanim', title: 'Kısayol tuşu', text: 'İstersen Ctrl+Alt+D pencereyi açmadan bağlar ya da keser (varsayılan kapalı).' },
  { icon: 'phone', cat: 'platform', title: 'Ağa göre bağlan', text: 'Android\'de yalnızca Wi‑Fi\'de ya da yalnızca mobil veride çalışır, öbür ağda duraklar. Bildirim engellenen reklam sayısını gösterir ve oradan tek dokunuşla kesilir.' },
  { icon: 'scan', cat: 'araclar', title: 'İstatistik', text: 'Son 7 günde engellenen reklam ve zararlı siteler, en çok engellenen adresler ve tünelden açılan siteler. Sayılar yalnızca senin cihazında tutulur.' },
  { icon: 'apps', cat: 'platform', title: 'Seçtiğim uygulamalar', text: 'Android\'de yalnızca seçtiğin uygulamalar (ör. bir tarayıcı ve Discord) LocalDNS\'ten geçer; bankacılık gibi diğerleri hiç etkilenmez.' },
  { icon: 'globe', cat: 'kullanim', title: 'Açık tema ve 16 dil', text: 'Koyu, açık ya da sistemin temasına uyan görünüm. Arayüz Türkçe, İngilizce, İspanyolca, Almanca, Arapça, Çince, Japonca, Hintçe ve diğer çok konuşulan dillerde.' },
  { icon: 'shield', cat: 'baglanti', title: 'Yedek DNS yolları', text: 'DoH engellenirse kendiliğinden DNS-over-TLS’e, IPv6’ya ya da başka bir güvenli DNS sağlayıcısına geçer. Hiçbiri cevap vermezse internet kesilmesin diye son çare olarak sağlayıcının DNS’ini kullanır ve bunu uyarıyla söyler; şifreli DNS geri gelince kendiliğinden döner.' },
  { icon: 'bolt', cat: 'kullanim', title: 'Anlık hız', text: 'Bağlıyken ana sayfada Discord\'un ve tünelden açılan sitelerin indirme / yükleme hızı küçük bir grafikle görünür.' },
  { icon: 'check', cat: 'kullanim', title: 'Yenilikler', text: 'Güncellemeden sonraki ilk açılışta o sürümde nelerin değiştiği küçük bir pencerede bir kez gösterilir.' },
  { icon: 'pc', cat: 'platform', title: 'Linux ve macOS', text: 'Terminal\'de sudo ./localdns ile başlar, arayüz tarayıcıda açılır. Sistemin DNS\'ini yönlendirir, kesince eski haline getirir.' },
  { icon: 'scan', cat: 'kullanim', title: 'Modern görünüm', text: 'Ana ekran bağlantı durumuna göre renk alır; vurgu rengini sen seçersin (Android 12+\'da duvar kâğıdından gelir, Windows 11\'de pencere Mica ile yarı saydam). Ayarlarda arama, gruplar ve süzülebilen log zaman çizelgesi. Ek kütüphane yok, bellek kullanımı aynı.' },
  { icon: 'check', cat: 'baglanti', title: 'Discord sorun giderici', text: 'Ana sayfadaki "Discord açılmıyor mu?" düğmesi Discord\'un adreslerini, sohbet bağlantısını, resim sunucusunu ve ses sunucusunu sırayla dener; sorunun nerede olduğunu ve ne yapman gerektiğini sade bir cümleyle söyler.' },
  { icon: 'bolt', cat: 'baglanti', title: 'Yöntemleri ağa göre hatırlar', text: 'Hangi sitede hangi bölme yönteminin çalıştığı cihazda, her ağ (ev Wi‑Fi’ı, mobil veri, iş yeri) için ayrı saklanır; uygulama yeniden açılınca ya da başka bir sağlayıcıya geçince siteler yöntem aramadan, ilk denemede açılır. Bir hafta kullanılmayan bilgi unutulur, Onarım hepsini sıfırlar.' },
  { icon: 'phone', cat: 'platform', title: 'Android TV', text: 'Aynı APK Android TV ve TV kutularında da çalışır: TV başlatıcısında görünür, kumandanın yön tuşlarıyla gezilir, geri tuşu açık pencereyi kapatır.' },
  { icon: 'pc', cat: 'platform', title: 'Windows on ARM', text: 'Snapdragon işlemcili dizüstüler için ayrı ARM64 sürümü (LocalDNS-arm64.zip): öykünme olmadan, daha hızlı ve daha az pille çalışır.' },
  { icon: 'undo', cat: 'baglanti', title: 'Her şeyi geri alır', text: "DNS kuralı ve proxy ayarı bağlanınca yazılır, çalıştığı her bağlanışta denetlenir. Bağlantıyı kesince, Çıkış'ı seçince ya da Windows kapanırken hepsi kaldırılır; program çökerse bir sonraki açılışta kendisi temizler." },
  { icon: 'tray', cat: 'kullanim', title: 'Sistem tepsisinde', text: 'Pencereyi kapatınca LocalDNS saatin yanındaki tepsiye iner, bağlantı açık kalır. Sağ tık menüsünden bağlanıp kesebilirsin.' },
  { icon: 'down', cat: 'kullanim', title: 'Kendini günceller', text: "Sağ üstteki ışık yeşilse en son sürümdesin, turuncuysa yeni sürüm var: dokununca uygulamanın içinde indirilir, doğrulanır ve kurulur. Windows, Android, Linux ve macOS'ta." },
  { icon: 'pc', cat: 'platform', title: 'Kurulum isteğe bağlı', text: "LocalDNS-Setup.exe programı Program Files'a kurar, Başlat menüsüne ekler; Ayarlar › Uygulamalar'dan kaldırılınca bütün ayarlar geri alınır. İstersen zip'teki tek dosyayı kurmadan da açabilirsin." },
  { icon: 'copy', cat: 'araclar', title: 'Ayarları taşı', text: 'Ayarlarını bir dosyaya kaydet, başka bir bilgisayara ya da telefona aktar. Windows, Android, Linux ve macOS aynı dosyayı kullanır.' },
];

export const INSTALL = [
  { title: 'İndir', text: 'Kurmak istersen LocalDNS-Setup.exe’yi, kurmadan kullanmak istersen LocalDNS.zip’i indir.' },
  { title: 'Aç', text: 'Setup’ı aç, yönetici iznine "Evet" de ve kurulumu onayla: Başlat menüsüne eklenir, Ayarlar › Uygulamalar’dan kaldırılır. Zip’te: ayıkla, LocalDNS.exe’ye çift tıkla.' },
  { title: 'Bağlan', text: "Güç düğmesine bas: Discord ve engelli siteler birlikte açılır. Discord'u ya da tarayıcıyı tamamen kapatıp yeniden aç." },
];

export const ANDROID_INSTALL = [
  { title: 'İndir', text: 'LocalDNS.apk dosyasını telefona indir ve aç; "bilinmeyen uygulamalar" izni sorulursa ver.' },
  { title: 'Bağlan', text: 'Düğmeye dokun ve Android\'in VPN onayına "Tamam" de. Trafik telefondan dışarı gitmez.' },
  { title: 'Yeniden aç', text: "Discord'u son kullanılanlardan tamamen kapatıp yeniden aç." },
  { title: 'Android TV', text: 'Aynı APK TV\'de de kurulur (ör. bir dosya yöneticisiyle). LocalDNS TV başlatıcısında görünür; kumandanın yön tuşlarıyla gezilir.' },
  { title: 'Güncelle', text: 'Yeni sürüm çıkınca telefona bildirim gelir, sağ üstteki ışık da turuncu yanar. Dokun, "Bu sürümü kur" de: yeni sürüm uygulamanın içinde inip kurulur, APK indirmen gerekmez.' },
];

// Şeffaflık: LocalDNS'in internete çıktığı her yer (kaynak kodundan; yeni bir bağlantı eklenirse burası da güncellenir)
export const TRANSPARENCY = {
  goes: [
    { icon: 'server', to: 'Seçtiğin güvenli DNS sağlayıcısı', when: 'Bağlıyken, her adres çözümünde', what: 'Çözülecek site adı, şifreli (DoH, gerekirse DoT). Varsayılan Cloudflare; Google, Quad9, AdGuard ya da kendi adresin. Sağlayıcı sorulan adları görür, bu yüzden sunucuyu sen seçersin. Seçtiğin sağlayıcıya ulaşılamazsa diğer güvenli DNS sağlayıcılarına geçilir.' },
    { icon: 'globe', to: 'İnternet sağlayıcının DNS\'i', when: 'Bağlıyken', what: 'Bir adın engelli olup olmadığını anlamak ve engelsiz sitelerin sana en yakın sunucusunu bulmak için site adı sorulur. Sağlayıcının LocalDNS olmadan da gördüğü bilgidir. Şifreli DNS sunucularının hiçbirine ulaşılamazsa, internet kesilmesin diye bütün adlar geçici olarak buraya sorulur; uygulama bunu uyarıyla söyler.' },
    { icon: 'arrow', to: 'Açtığın siteler ve Discord', when: 'Her bağlantıda', what: 'Bağlantı doğrudan siteye gider. Arada LocalDNS\'in ya da başka birinin sunucusu yoktur.' },
    { icon: 'down', to: 'GitHub: yeni sürüm denetimi', when: 'Uygulama açılınca ve birkaç saatte bir', what: 'Yalnızca "yeni sürüm var mı?" sorusu. Kendiliğinden hiçbir şey indirilmez; F-Droid ve Homebrew sürümlerinde güncellemeyi mağaza yapar.' },
    { icon: 'block', to: 'Reklam ve zararlı site listeleri', when: 'Yalnızca bu anahtarları açtıysan, haftada bir', what: 'Listeler GitHub\'dan (yedeği GitLab) indirilir. Hangi sitelere girdiğin gönderilmez; eşleştirme cihazında yapılır.' },
    { icon: 'head', to: 'Discord ses sunucusu', when: 'Bağlıyken', what: 'Ana sayfadaki gecikme (ms) için küçük bir ölçüm paketi.' },
    { icon: 'menu', to: 'GitHub hata kaydı', when: 'Yalnızca "GitHub\'da bildir"e basarsan', what: 'Tarayıcıda dolu bir form açılır; göndermeden önce okur, istediğini silersin.' },
  ],
  never: ['Kullanım istatistiği ya da telemetri', 'Ziyaret ettiğin sitelerin listesi', 'Cihaz ya da reklam kimliği', 'Otomatik çökme raporu', 'Hesap, e-posta, telefon numarası'],
  local: ['Ayarların', 'Son 7 günün sayıları (İstatistik)', 'Hangi sitede hangi bölme yönteminin çalıştığı', 'Kayıtlar (Loglar)'],
  site: 'Bu site GitHub Pages\'te durur: çerez, analiz aracı ve reklam yok; yazı tipleri de siteyle birlikte gelir.',
};

export const LINUX_INSTALL = [
  { title: 'Kur', text: 'Terminal\'e aşağıdaki komutu yapıştır: en son sürümü indirir, SHA-256 özetini doğrular ve /usr/local/bin/localdns olarak kurar. İstersen .tar.gz dosyasını aşağıdan elle de indirebilirsin.' },
  { title: 'Başlat', text: 'sudo localdns çalıştır; arayüz tarayıcıda açılır. Kapattıysan yeniden açmak için yine sudo localdns.' },
  { title: 'Bağlan', text: 'Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca sistemin DNS ayarı eski haline döner. Ayarlar\'daki "Bilgisayar açılınca başlat" ile her açılışta arka planda başlar.' },
];

export const MAC_INSTALL = [
  { title: 'Kur', text: 'Terminal\'i aç, aşağıdaki komutu yapıştır (Apple Silicon ve Intel\'i kendisi seçer). Homebrew kullanıyorsan ikinci komut da olur.' },
  { title: 'Başlat', text: 'sudo localdns — Mac şifreni ister, arayüz tarayıcıda açılır. Dosyayı tarayıcıyla indirdiysen klasörde bir kez xattr -dr com.apple.quarantine . de (komutla ya da Homebrew ile kurunca gerekmez).' },
  { title: 'Bağlan', text: 'Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca Wi‑Fi/Ethernet DNS ayarı eski haline döner. Ayarlar\'daki "Bilgisayar açılınca başlat" ile her açılışta arka planda başlar.' },
];
export const INSTALL_CMD = 'curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh | sh';
export const BREW_CMD = 'brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS && brew install localdns';

export const REQS = ['Windows 10 ya da 11, 64 bit (x64 ya da ARM64)', "Microsoft Edge WebView2 (Windows'ta hazır gelir)", 'Yönetici izni'];

export const FAQ = [
  { id: 'smartscreen', q: 'Windows "bilgisayarınızı korudu" diyor. Virüs mü?', a: 'Hayır. LocalDNS henüz bir kod imzalama sertifikasıyla imzalanmadığı için Windows yeni ve az indirilen dosyalarda bu uyarıyı (SmartScreen) gösterir. "Ek bilgi"ye, sonra "Yine de çalıştır"a bas. Dosyalar GitHub Actions ile bu depodaki açık koddan derlenir; sürüm sayfasındaki SHA256SUMS.txt ile doğrulayabilirsin. Ücretsiz imza için SignPath Foundation\'a başvuruldu; imzalı sürüm çıkınca bu uyarı azalır.' },
  { q: 'Telefonda da çalışıyor mu?', a: 'Evet, Android sürümü var (7.0 ve üstü). Telefonda yalnızca kendi içinde çalışan bir yerel VPN açar: Discord ve tarayıcı dahil bütün uygulamalar LocalDNS\'ten geçer; istersen Ayarlar\'dan yalnızca seçtiğin uygulamalarla sınırlayabilirsin. Ses doğrudan gider.' },
  { q: 'Linux\'ta çalışıyor mu?', a: 'Evet, 64 bit Linux için (x86_64 ve arm64) sürüm var. Tek komutla kurup sudo localdns ile başlatırsın, arayüz tarayıcıda açılır. Bağlanınca sistemin DNS\'i LocalDNS\'e yönlendirilir (systemd-resolved varsa geçici bir ayar dosyasıyla, yoksa /etc/resolv.conf ile); kesince eski hali geri gelir. Uygulama içi güncelleme ve açılışta başlatma Linux\'ta da var.' },
  { q: 'Mac\'te çalışıyor mu?', a: 'Evet, macOS 11 ve üstü için Apple Silicon (M1 ve sonrası) ve Intel sürümü var. Terminal\'de tek komutla kurup sudo localdns ile başlatırsın, arayüz tarayıcıda açılır. Bağlanınca Wi‑Fi ve Ethernet\'in DNS\'i 127.0.0.1 yapılır, kesince eski değerler geri konur. Terminal\'deki kurulum komutuyla ya da Homebrew ile kurarsan macOS engeli çıkmaz; tarayıcıyla indirdiysen klasörde bir kez xattr -dr com.apple.quarantine . demen gerekir (uygulama Apple\'a ücretli imzalatılmadı). Uygulama içi güncelleme ve açılışta başlatma Mac\'te de var.' },
  { q: 'Bağlıyken oyunda (CS2 vb.) ping yükseliyor ya da paket kaybı oluyor.', a: 'LocalDNS ses ve oyun paketlerine dokunmaz: yalnızca DNS sorularını ve HTTPS bağlantılarının ilk paketini işler. 2.0.29 ile eski ses düzeltmesi (zapret) tamamen kaldırıldı; kurulu kaldıysa uygulama onu ilk açılışta durdurup siler. Bağlıyken yapılan denetim de Windows\'un DNS önbelleğini boşaltmaz. Sorun sürüyorsa uygulamayı güncelle.' },
  { q: 'Discord uygulamasında ses hâlâ bağlanmıyor.', a: 'Önce Discord\'u tamamen kapatıp (sağ alttaki simgeden "Discord\'dan çık") yeniden aç ve LocalDNS\'in bağlı olduğundan emin ol. Discord\'daki "Hizmet Kalitesi Yüksek Paket Önceliği" seçeneğini kapatmak da yardımcı olur.' },
  { q: 'Bilgisayarımın DNS ayarı değişiyor mu?', a: "Kalıcı olarak hayır. Bağlıyken bütün adresler LocalDNS'in güvenli DNS'inden çözülür ve tarayıcıya bir proxy betiği verilir. Bağlantıyı kesince hepsi geri alınır." },
  { q: 'Engelli bir site hâlâ açılmıyor.', a: "Tarayıcıyı tamamen kapatıp yeniden aç; tarayıcının kendi VPN'i ve \"DNS-over-HTTPS / güvenli DNS\" ayarı kapalı olsun. Ana sayfadaki Tarayıcı satırı \"Proxy'yi kullanıyor\" demeli. Sonra Ayarlar > Site testi'ne (Android'de Loglar sekmesinde) sitenin adresini yaz: engelin türünü ve hangi yöntemin çalıştığını söyler. \"Siteye bağlanılamıyor\" derse site IP adresinden engellenmiştir; bunu LocalDNS aşamaz." },
  { q: 'Bir hata buldum, nasıl bildiririm?', a: 'Uygulamada Loglar > Sorun raporu > "GitHub\'da bildir"e bas. Tarayıcıda GitHub açılır ve sürüm, sistem, ayarların özeti ve son kayıtlar hazır doldurulmuş olur; ne olduğunu birkaç cümleyle yazıp gönderirsin (GitHub hesabı gerekir). Ziyaret ettiğin siteler rapora girmez. Uygulama açılmıyorsa aşağıdaki "Sorun bildir" bağlantısını kullan.' },
  { q: 'Reklam engelleyici her reklamı keser mi?', a: 'Sitelerin ve uygulamaların çoğundaki reklam ve izleyicileri keser, çünkü onları sunan adreslere bağlanılamaz. YouTube video reklamları ve Instagram/Facebook akışındaki reklamlar içerikle aynı adresten geldiği için kesilemez. Tarayıcıda "güvenli DNS" (Android\'de Ayarlar › Ağ › Özel DNS) açıksa tarayıcı LocalDNS\'i atlar; kapalı olmalı.' },
  { q: 'Bilgisayar ya da telefon açılınca kendiliğinden başlar mı?', a: 'Yalnızca sen istersen. Ayarlar > Başlangıç ve uyarılar\'da "Windows açılınca başlat" ve "Açılınca bağlan" anahtarları var (Android\'de yalnızca "Uygulama açılınca bağlan"); hepsi varsayılan olarak kapalı. Kapalıyken LocalDNS\'i her zamanki gibi elle açıp bağlanırsın. Android\'in "Her zaman açık VPN" ayarı da desteklenir.' },
  { q: 'Reklam engelleyici bir siteyi bozdu, ne yapmalıyım?', a: 'Loglar sekmesindeki "Son engellenenler" listesinde o sitenin adresini bul ve "İzin ver"e bas; yeniden bağlanmaya gerek kalmadan açılır. Sorun sürerse "Sorun raporunu kopyala" ile raporu GitHub\'daki sorun kaydına yapıştırabilirsin; rapora ziyaret ettiğin siteler girmez.' },
  { q: 'Zararlı site koruması neyi engeller?', a: 'Bilinen dolandırıcılık, oltalama (sahte banka ya da giriş sayfası) ve virüs dağıtan siteleri, bağlanmadan önce DNS\'te keser. Liste Hagezi\'nin Threat Intelligence Feeds listesidir (~263 bin adres), açınca indirilir ve haftada bir yenilenir. Reklam engelleyiciden ayrı bir anahtardır.' },
  { q: 'Nasıl güncellerim?', a: 'Uygulamanın sağ üstündeki ışık yeşilse en son sürümü kullanıyorsun, turuncu yanıyorsa yeni sürüm var. Işığa dokunup "Bu sürümü kur" de: sürüm uygulamanın içinde indirilir, sağlama toplamıyla doğrulanır ve kurulur; ayarların korunur. Android ilk seferde bir kez kurulum izni ister. Android\'de yeni sürüm çıkınca uygulama kapalıyken de bildirim gelir; istersen Ayarlar\'dan kapatabilirsin.' },
  { q: 'Nasıl tamamen kapatırım ya da kaldırırım?', a: "Tepsi simgesine sağ tıklayıp Çıkış'ı seç; bütün kurallar geri alınır. Kaldırmak için .exe dosyasını silmen yeterli. İnternet bozulursa Ayarlar'daki \"DNS'i onar\" düğmesini kullan." },
];
