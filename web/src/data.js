// Sitedeki bütün metinler: yalnızca uygulamanın gerçekten yaptıkları.
// Pages derlemesinde VITE_REPO=kullanıcı/depo verilir; indirmeler GitHub Releases'tan gelir.
const REPO = import.meta.env.VITE_REPO || '';
const REL = REPO ? `https://github.com/${REPO}/releases/latest/download/` : '';
export const APP = {
  // Sürüm adı Pages derlemesinde son GitHub sürümünden alınır
  version: (import.meta.env.VITE_VERSION || 'v2.0.11').replace(/^v/, ''), os: 'Windows 10 ve 11 (64 bit)',
  file: REL + 'LocalDNS.zip', apk: REL + 'LocalDNS.apk', apkOs: 'Android 7.0 ve üstü',
  github: REPO ? `https://github.com/${REPO}` : '',
};

export const NAV = [
  { id: 'nasil', label: 'Nasıl çalışır' },
  { id: 'uygulama', label: 'Uygulama' },
  { id: 'modlar', label: 'Modlar' },
  { id: 'reklam', label: 'Reklam' },
  { id: 'ses', label: 'Ses' },
  { id: 'kurulum', label: 'Kurulum' },
  { id: 'sss', label: 'SSS' },
];

export const MODES = [
  { id: 'discord', icon: 'head', name: 'Discord', short: 'Sadece Discord, ses dahil',
    lead: 'Discord uygulaması, tarayıcıda Discord ve sesli sohbet.',
    points: ['discord.com, discord.gg, discord.media ve diğer Discord adresleri', 'Diğer sitelere ve programlara dokunmaz', 'Ses yine de bağlanmazsa isteğe bağlı UDP aşması (zapret)'] },
  { id: 'web', icon: 'globe', name: 'Web', short: 'Erişim engelli siteler',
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
  { k: 'ok', t: 'Yalnızca DNS engeli', d: 'Web modu açar.' },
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
    { k: 'bad', t: 'Kesemedikleri', d: 'YouTube video reklamları ve Instagram akışındaki sponsorlu gönderiler gibi içerikle aynı adresten gelen reklamlar.' },
  ],
  rows: [['doubleclick.net', 'engellendi', 'bad'], ['googlesyndication.com', 'engellendi', 'bad'], ['discord.com', 'geçti', 'ok'], ['app-measurement.com', 'engellendi', 'bad']],
};

export const INSTALL = [
  { title: 'İndir', text: 'LocalDNS.zip dosyasını indir.' },
  { title: 'Çıkar', text: 'Zip\'e sağ tıkla, "Tümünü ayıkla"yı seç.' },
  { title: 'Aç', text: 'LocalDNS.exe\'ye çift tıkla, yönetici iznine "Evet" de.' },
  { title: 'Bağlan', text: "Modu seç (Discord ya da Web), güç düğmesine bas. Discord'u ya da tarayıcıyı tamamen kapatıp yeniden aç." },
];

export const ANDROID_INSTALL = [
  { title: 'İndir', text: 'LocalDNS.apk dosyasını telefona indir ve aç; "bilinmeyen uygulamalar" izni sorulursa ver.' },
  { title: 'Bağlan', text: 'Discord modunu seç, düğmeye dokun ve Android\'in VPN onayına "Tamam" de. Trafik telefondan dışarı gitmez.' },
  { title: 'Yeniden aç', text: "Discord'u son kullanılanlardan tamamen kapatıp yeniden aç." },
  { title: 'Güncelle', text: 'Sağ üstteki ışık turuncu yanınca ona dokun, "Bu sürümü kur" de: yeni sürüm uygulamanın içinde inip kurulur, APK indirmen gerekmez.' },
];

export const REQS = ['Windows 10 ya da 11, 64 bit', "Microsoft Edge WebView2 (Windows'ta hazır gelir)", 'Yönetici izni'];

export const FAQ = [
  { q: 'Telefonda da çalışıyor mu?', a: 'Evet, Android sürümü var (7.0 ve üstü). Telefonda yalnızca kendi içinde çalışan bir yerel VPN açar: Discord modunda yalnızca Discord uygulaması, "Tüm uygulamalar" modunda tarayıcı da LocalDNS\'ten geçer. Ses doğrudan gider.' },
  { q: "Antivirüs zapret'i engelledi, ne yapmalıyım?", a: 'Windows Defender, zapret\'in kullandığı WinDivert sürücüsünü "HackTool" diye işaretleyebilir; bu bir yanlış alarmdır. Uygulamada çıkan "Defender istisnası ekle ve yeniden indir" düğmesine bas. Düğme yalnızca LocalDNS\'in zapret klasörünü istisnaya ekler.' },
  { q: 'Discord uygulamasında ses hâlâ bağlanmıyor.', a: 'Önce Discord\'u tamamen kapatıp yeniden aç. Olmazsa Ayarlar\'dan ses aşmasını (zapret) aç; yine olmazsa sıradaki yöntemi seç ve ses kanalına yeniden gir. Discord\'daki "Hizmet Kalitesi Yüksek Paket Önceliği" seçeneğini kapatmak da yardımcı olur.' },
  { q: 'Bilgisayarımın DNS ayarı değişiyor mu?', a: "Kalıcı olarak hayır. Discord modunda Windows'a yalnızca Discord adresleri için kural eklenir. Web modunda ve reklam engelleyici açıkken bütün adresler LocalDNS'in güvenli DNS'inden çözülür; Web modunda tarayıcıya bir proxy betiği de verilir. Bağlantıyı kesince hepsi geri alınır." },
  { q: 'Web modunda site hâlâ açılmıyor.', a: "Tarayıcıyı tamamen kapatıp yeniden aç; tarayıcının kendi VPN'i ve \"DNS-over-HTTPS / güvenli DNS\" ayarı kapalı olsun. Ana sayfadaki Tarayıcı satırı \"Proxy'yi kullanıyor\" demeli. Sonra Ayarlar > Site testi'ne (Android'de Loglar sekmesinde) sitenin adresini yaz: engelin türünü ve hangi yöntemin çalıştığını söyler. \"Siteye bağlanılamıyor\" derse site IP adresinden engellenmiştir; bunu LocalDNS aşamaz." },
  { q: 'Reklam engelleyici her reklamı keser mi?', a: 'Sitelerin ve uygulamaların çoğundaki reklam ve izleyicileri keser, çünkü onları sunan adreslere bağlanılamaz. YouTube video reklamları ve Instagram/Facebook akışındaki reklamlar içerikle aynı adresten geldiği için kesilemez. Tarayıcıda "güvenli DNS" (Android\'de Ayarlar › Ağ › Özel DNS) açıksa tarayıcı LocalDNS\'i atlar; kapalı olmalı.' },
  { q: 'Nasıl güncellerim?', a: 'Uygulamanın sağ üstündeki ışık yeşilse en son sürümü kullanıyorsun, turuncu yanıyorsa yeni sürüm var. Işığa dokunup "Bu sürümü kur" de: sürüm uygulamanın içinde indirilir, sağlama toplamıyla doğrulanır ve kurulur; ayarların korunur. Android ilk seferde bir kez kurulum izni ister.' },
  { q: 'Nasıl tamamen kapatırım ya da kaldırırım?', a: "Tepsi simgesine sağ tıklayıp Çıkış'ı seç; bütün kurallar geri alınır. Kaldırmak için .exe dosyasını silmen yeterli. İnternet bozulursa Ayarlar'daki \"DNS'i onar\" düğmesini kullan." },
];
