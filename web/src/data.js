// Sitedeki bütün metinler: yalnızca uygulamanın gerçekten yaptıkları.
// Pages derlemesinde VITE_REPO=kullanıcı/depo verilir; indirmeler GitHub Releases'tan gelir.
const REPO = import.meta.env.VITE_REPO || '';
const REL = REPO ? `https://github.com/${REPO}/releases/latest/download/` : '';
export const APP = {
  // Sürüm adı Pages derlemesinde son GitHub sürümünden alınır
  version: (import.meta.env.VITE_VERSION || 'v2.0.16').replace(/^v/, ''), os: 'Windows 10 ve 11 (64 bit)',
  file: REL + 'LocalDNS.zip', apk: REL + 'LocalDNS.apk', apkOs: 'Android 7.0 ve üstü',
  linux: REL + 'LocalDNS-linux-amd64.tar.gz', linuxArm: REL + 'LocalDNS-linux-arm64.tar.gz',
  mac: REL + 'LocalDNS-macos-arm64.tar.gz', macIntel: REL + 'LocalDNS-macos-amd64.tar.gz',
  github: REPO ? `https://github.com/${REPO}` : '',
  issue: REPO ? `https://github.com/${REPO}/issues/new?template=hata.yml` : '',
};

// Ziyaretçinin cihazına göre indirilecek dosya: Android'de APK, Linux'ta tar.gz (ARM'de arm64), Windows'ta zip.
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
  return { os: 'windows', href: APP.file, label: 'Windows için indir', file: true };
}

export const NAV = [
  { id: 'nasil', label: 'Nasıl çalışır' },
  { id: 'uygulama', label: 'Uygulama' },
  { id: 'modlar', label: 'Ne açar?' },
  { id: 'reklam', label: 'Reklam' },
  { id: 'ozellikler', label: 'Özellikler' },
  { id: 'ses', label: 'Ses' },
  { id: 'kurulum', label: 'Kurulum' },
  { id: 'sss', label: 'SSS' },
];

export const MODES = [
  { id: 'discord', icon: 'head', name: 'Discord',
    lead: 'Discord uygulaması, tarayıcıda Discord ve sesli sohbet.',
    points: ['discord.com, discord.gg, discord.media ve diğer Discord adresleri', 'Ses doğrudan bağlanır; gerekirse isteğe bağlı UDP aşması (zapret)'] },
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

const PORTS = '19294-19344,50000-65535';
const BASE = [`--wf-udp=${PORTS}`, `--filter-udp=${PORTS}`];
export const METHODS = [
  { n: 1, name: 'Standart', text: 'Yalnızca Discord ve STUN ses paketlerinden önce sahte paket gönderir. Çoğu bağlantıda yeterli.',
    args: [...BASE, '--filter-l7=discord,stun', '--dpi-desync=fake', '--dpi-desync-repeats=6'] },
  { n: 2, name: 'Güçlü', text: 'Ses portlarındaki tüm paketlere sahte ve değiştirilmiş paket ekler.',
    args: [...BASE, '--dpi-desync=fake,tamper', '--dpi-desync-any-protocol', '--dpi-desync-repeats=6'] },
  { n: 3, name: 'Alternatif', text: 'Sahte paketi daha çok tekrar eder ve bağlantının yalnızca ilk paketlerine uygular.',
    args: [...BASE, '--dpi-desync=fake', '--dpi-desync-any-protocol', '--dpi-desync-cutoff=n4', '--dpi-desync-repeats=11'] },
];

export const SAFETY = [
  { icon: 'bolt', title: 'Anında bağlanır', text: "DNS kuralı ve proxy ayarı doğrudan Windows'a yazılır, kuralın çalıştığı her bağlanışta denetlenir. Kesince her şey aynı anda geri alınır." },
  { icon: 'tray', title: 'Sistem tepsisinde', text: 'Pencereyi kapatınca LocalDNS saatin yanındaki tepsiye iner, bağlantı açık kalır. Sağ tık menüsünden bağlanıp kesebilirsin.' },
  { icon: 'undo', title: 'Her şeyi geri alır', text: "Bağlantıyı kesince, Çıkış'ı seçince ya da Windows kapanırken eklediği bütün kuralları kaldırır. Program çökerse bir sonraki açılışta kendisi temizler." },
  { icon: 'shield', title: 'Kendini günceller', text: 'Kurulum sihirbazı yok. Sağ üstteki ışık yeşilse en son sürümdesin, turuncuysa yeni sürüm var: dokununca uygulamanın içinde indirilir, doğrulanır ve kurulur. Windows\'ta da Android\'de de.' },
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
export const FEATURES = [
  { icon: 'power', title: 'Açılışta başlat', text: 'İstersen Windows açılınca tepside başlar, uygulama açılınca bağlanır. Anahtar varsayılan olarak kapalı: kapalıyken LocalDNS\'i sen açarsın.' },
  { icon: 'bolt', title: 'En hızlı DNS', text: '"Hızı ölç" her DNS sunucusunun cevap süresini gösterir. "Otomatik seç" açıksa her bağlanışta en hızlı iki sunucu kullanılır.' },
  { icon: 'shield', title: 'Bağlantı uyarıları', text: 'Bağlantı koparsa ve geri gelirse bildirim gösterir. DNS kuralı başka bir program tarafından silinirse ya da telefonda motor durursa kendiliğinden yeniden kurar.' },
  { icon: 'head', title: 'Ses yöntemini bulur', text: 'Ses sunucusuna gecikme ms olarak görünür. Discord\'da ses bağlanmıyorsa "Yöntemleri otomatik dene": yöntemler sırayla denenir, ses gelince "Ses geliyor"a basarsın, o yöntemde kalır.' },
  { icon: 'check', title: 'Tek dokunuşla izin', text: 'Loglar\'daki "Son engellenenler" listesi reklam engelleyicinin kestiği adresleri gösterir. Bozulan site için "İzin ver"e basarsın, yeniden bağlanmadan açılır.' },
  { icon: 'menu', title: 'Sorun raporu', text: 'Tek tuşla sürüm, sistem, ayar özeti ve son kayıtlar panoya kopyalanır. Ziyaret ettiğin siteler, izin verdiğin siteler ve özel DNS adresin rapora girmez.' },
  { icon: 'pc', title: 'Kısayol tuşu', text: 'İstersen Ctrl+Alt+D pencereyi açmadan bağlar ya da keser (varsayılan kapalı).' },
  { icon: 'phone', title: 'Ağa göre bağlan', text: 'Android\'de yalnızca Wi‑Fi\'de ya da yalnızca mobil veride çalışır, öbür ağda duraklar. Bildirim engellenen reklam sayısını gösterir ve oradan tek dokunuşla kesilir.' },
  { icon: 'scan', title: 'İstatistik', text: 'Son 7 günde engellenen reklam ve zararlı siteler, en çok engellenen adresler ve tünelden açılan siteler. Sayılar yalnızca senin cihazında tutulur.' },
  { icon: 'apps', title: 'Seçtiğim uygulamalar', text: 'Android\'de yalnızca seçtiğin uygulamalar (ör. bir tarayıcı ve Discord) LocalDNS\'ten geçer; bankacılık gibi diğerleri hiç etkilenmez.' },
  { icon: 'globe', title: 'Açık tema ve 16 dil', text: 'Koyu, açık ya da sistemin temasına uyan görünüm. Arayüz Türkçe, İngilizce, İspanyolca, Almanca, Arapça, Çince, Japonca, Hintçe ve diğer çok konuşulan dillerde.' },
  { icon: 'shield', title: 'Yedek DNS yolları', text: 'DoH engellenirse kendiliğinden DNS-over-TLS’e, IPv6’ya ya da başka bir güvenli DNS sağlayıcısına geçer.' },
  { icon: 'bolt', title: 'Anlık hız', text: 'Bağlıyken ana sayfada Discord\'un ve tünelden açılan sitelerin indirme / yükleme hızı küçük bir grafikle görünür.' },
  { icon: 'check', title: 'Yenilikler', text: 'Güncellemeden sonraki ilk açılışta o sürümde nelerin değiştiği küçük bir pencerede bir kez gösterilir.' },
  { icon: 'pc', title: 'Linux ve macOS', text: 'Terminal\'de sudo ./localdns ile başlar, arayüz tarayıcıda açılır. Sistemin DNS\'ini yönlendirir, kesince eski haline getirir.' },
  { icon: 'copy', title: 'Ayarları taşı', text: 'Ayarlarını bir dosyaya kaydet, başka bir bilgisayara ya da telefona aktar. Windows, Android, Linux ve macOS aynı dosyayı kullanır.' },
];

export const INSTALL = [
  { title: 'İndir', text: 'LocalDNS.zip dosyasını indir.' },
  { title: 'Çıkar', text: 'Zip\'e sağ tıkla, "Tümünü ayıkla"yı seç.' },
  { title: 'Aç', text: 'LocalDNS.exe\'ye çift tıkla, yönetici iznine "Evet" de.' },
  { title: 'Bağlan', text: "Güç düğmesine bas: Discord ve engelli siteler birlikte açılır. Discord'u ya da tarayıcıyı tamamen kapatıp yeniden aç." },
];

export const ANDROID_INSTALL = [
  { title: 'İndir', text: 'LocalDNS.apk dosyasını telefona indir ve aç; "bilinmeyen uygulamalar" izni sorulursa ver.' },
  { title: 'Bağlan', text: 'Düğmeye dokun ve Android\'in VPN onayına "Tamam" de. Trafik telefondan dışarı gitmez.' },
  { title: 'Yeniden aç', text: "Discord'u son kullanılanlardan tamamen kapatıp yeniden aç." },
  { title: 'Güncelle', text: 'Yeni sürüm çıkınca telefona bildirim gelir, sağ üstteki ışık da turuncu yanar. Dokun, "Bu sürümü kur" de: yeni sürüm uygulamanın içinde inip kurulur, APK indirmen gerekmez.' },
];

export const LINUX_INSTALL = [
  { title: 'İndir', text: 'LocalDNS-linux-amd64.tar.gz (ARM için arm64) dosyasını indir, tar xzf ile aç.' },
  { title: 'Başlat', text: 'Klasörde sudo ./localdns çalıştır; arayüz tarayıcıda açılır (açılmazsa 127.0.0.1:8053).' },
  { title: 'Bağlan', text: 'Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca sistemin DNS ayarı eski haline döner.' },
];

export const MAC_INSTALL = [
  { title: 'İndir', text: 'Terminal\'i aç ve aşağıdaki komutu yapıştır (Intel Mac\'te arm64 yerine amd64). Tarayıcıyla indirdiysen klasörde bir kez: xattr -dr com.apple.quarantine .' },
  { title: 'Başlat', text: 'cd LocalDNS && sudo ./localdns — Mac şifreni ister, arayüz tarayıcıda açılır.' },
  { title: 'Bağlan', text: 'Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca Wi‑Fi/Ethernet DNS ayarı eski haline döner.' },
];
export const MAC_CMD = 'curl -L https://github.com/utkuince07/LocalDNS/releases/latest/download/LocalDNS-macos-arm64.tar.gz | tar xz';

export const REQS = ['Windows 10 ya da 11, 64 bit', "Microsoft Edge WebView2 (Windows'ta hazır gelir)", 'Yönetici izni'];

export const FAQ = [
  { q: 'Telefonda da çalışıyor mu?', a: 'Evet, Android sürümü var (7.0 ve üstü). Telefonda yalnızca kendi içinde çalışan bir yerel VPN açar: Discord ve tarayıcı dahil bütün uygulamalar LocalDNS\'ten geçer; istersen Ayarlar\'dan yalnızca seçtiğin uygulamalarla sınırlayabilirsin. Ses doğrudan gider.' },
  { q: 'Linux\'ta çalışıyor mu?', a: 'Evet, 64 bit Linux için (x86_64 ve arm64) sürüm var. sudo ./localdns ile başlatırsın, arayüz tarayıcıda açılır. Bağlanınca sistemin DNS\'i LocalDNS\'e yönlendirilir (systemd-resolved varsa geçici bir ayar dosyasıyla, yoksa /etc/resolv.conf ile); kesince eski hali geri gelir. Ses düzeltmesi (zapret) ve otomatik güncelleme Linux\'ta yok.' },
  { q: 'Mac\'te çalışıyor mu?', a: 'Evet, macOS 11 ve üstü için Apple Silicon (M1 ve sonrası) ve Intel sürümü var. Terminal\'de sudo ./localdns ile başlatırsın, arayüz tarayıcıda açılır. Bağlanınca Wi‑Fi ve Ethernet\'in DNS\'i 127.0.0.1 yapılır, kesince eski değerler geri konur. Uygulama Apple\'a ücretli imzalatılmadığı için tarayıcıyla indirdiysen klasörde bir kez xattr -dr com.apple.quarantine . demen gerekir; Terminal\'deki curl komutuyla indirirsen gerekmez. Ses düzeltmesi (zapret) ve otomatik güncelleme Mac\'te yok.' },
  { q: "Antivirüs zapret'i engelledi, ne yapmalıyım?", a: 'Windows Defender, zapret\'in kullandığı WinDivert sürücüsünü "HackTool" diye işaretleyebilir; bu bir yanlış alarmdır. Uygulamada çıkan "Defender istisnası ekle ve yeniden indir" düğmesine bas. Düğme yalnızca LocalDNS\'in zapret klasörünü istisnaya ekler.' },
  { q: 'Discord uygulamasında ses hâlâ bağlanmıyor.', a: 'Önce Discord\'u tamamen kapatıp yeniden aç. Olmazsa Ayarlar\'dan ses aşmasını (zapret) aç; yine olmazsa sıradaki yöntemi seç ve ses kanalına yeniden gir. Discord\'daki "Hizmet Kalitesi Yüksek Paket Önceliği" seçeneğini kapatmak da yardımcı olur.' },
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
