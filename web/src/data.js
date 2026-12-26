// Sitedeki bütün metinler: yalnızca uygulamanın gerçekten yaptıkları.
// Depo adı ve son sürüm derlemede verilir (bkz. vite.config.js); indirmeler GitHub Releases'tan gelir.
import { t } from './i18n.js';

const REPO = import.meta.env.VITE_REPO || '';
const REL = REPO ? `https://github.com/${REPO}/releases/latest/download/` : '';
export const APP = {
  // Sürüm adı derlemede son GitHub sürümünden alınır
  version: (import.meta.env.VITE_VERSION || '').replace(/^v/, ''),
  // Son sürümün yayın tarihi (derlemede verilir); yoksa gösterilmez
  released: import.meta.env.VITE_DATE || '', os: t('Windows 10 ve 11 (64 bit)', "Windows 10 and 11 (64-bit)"),
  setup: REL + 'LocalDNS-Setup.exe', setupArm: REL + 'LocalDNS-Setup-arm64.exe', apk: REL + 'LocalDNS.apk', apkOs: t('Android 7.0 ve üstü', "Android 7.0 or later"),
  // Linux ve macOS tek dosya: işlemci türü (x86_64 / ARM, Intel / Apple Silicon) fark etmez
  linux: REL + 'LocalDNS-linux.run', mac: REL + 'LocalDNS-macos.tar.gz',
  github: REPO ? `https://github.com/${REPO}` : '',
  issue: REPO ? `https://github.com/${REPO}/issues/new?template=hata.yml` : '',
  discuss: REPO ? `https://github.com/${REPO}/issues/new?template=soru.yml` : '',
};

// Ziyaretçinin cihazına göre indirilecek dosya: Android'de APK, Linux'ta LocalDNS-linux.run, Windows'ta kurulum dosyası (LocalDNS-Setup.exe).
// Mac'te LocalDNS-macos.tar.gz (Apple Silicon ve Intel'de çalışır). iPhone / iPad için
// sürüm yok: kurulum bölümüne gider.
export function myDownload(ua = typeof navigator !== 'undefined' ? navigator.userAgent : '') {
  if (/Android/i.test(ua)) return { os: 'android', href: APP.apk, label: t('Android için indir', "Download for Android"), file: true };
  if (/iPhone|iPad|iPod/i.test(ua) || (/Macintosh/i.test(ua) && typeof navigator !== 'undefined' && navigator.maxTouchPoints > 1))
    return { os: 'ios', href: '#kurulum', label: t('Kurulum', "Install"), file: false };
  if (/Macintosh|Mac OS X/i.test(ua)) return { os: 'mac', href: APP.mac, label: t('macOS için indir', "Download for macOS"), file: true };
  if (/Linux|X11|CrOS/i.test(ua) && !/Windows/i.test(ua))
    return { os: 'linux', href: APP.linux, label: t('Linux için indir', "Download for Linux"), file: true };
  return { os: 'windows', href: APP.setup, label: t('Windows için indir', "Download for Windows"), file: true };
}

// Kurulum bölümüne in ve o sistemin sekmesini aç (Linux/macOS'ta komutlar orada)
export function goInstall(os) {
  if (typeof window === 'undefined') return;
  if (os) window.dispatchEvent(new CustomEvent('ld:os', { detail: os }));
  document.getElementById('kurulum')?.scrollIntoView();
  history.replaceState(null, '', '#kurulum');
}

// Ana ekrandaki "3 adımda" şeridi: ilk bakışta ne yapılacağı; her adım ilgili bölüme götürür
export const QUICK = [
  { n: 1, icon: 'down', to: 'kurulum', title: t('İndir', 'Download'), text: t('Windows, Android, Linux ya da Mac', 'Windows, Android, Linux or Mac') },
  { n: 2, icon: 'check', to: 'kurulum', title: t('Aç', 'Open'), text: t('Bir dakikada hazır, hesap gerekmez', 'Ready in a minute, no account') },
  { n: 3, icon: 'power', to: 'uygulama', title: t('Bağlan', 'Connect'), text: t('Tek düğme: Discord ve siteler açılır', 'One button: Discord and sites open') },
];

export const NAV = [
  { id: 'nasil', icon: 'info', label: t('Nasıl çalışır', "How it works") },
  { id: 'uygulama', icon: 'pc', label: t('Uygulama', "App") },
  { id: 'ozellikler', icon: 'star', label: t('Özellikler', "Features") },
  { id: 'seffaflik', icon: 'shield', label: t('Şeffaflık', "Transparency") },
  { id: 'kurulum', icon: 'down', label: t('Kurulum', "Install") },
  { id: 'sss', icon: 'help', label: t('SSS', "FAQ") },
];

export const MODES = [
  { id: 'discord', icon: 'head', name: 'Discord',
    lead: t('Discord uygulaması, tarayıcıda Discord ve sesli sohbet.', "The Discord app, Discord in the browser, and voice chat."),
    points: [t('discord.com, discord.gg ve Discord\'un diğer adresleri', "discord.com, discord.gg and Discord's other addresses"), t('Sesli sohbet doğrudan bağlanır; sese ve oyunlara dokunulmaz', "Voice connects directly; voice and games are never touched")] },
  { id: 'web', icon: 'globe', name: t('Engelli siteler', "Blocked sites"),
    lead: t('Erişim engeli konmuş sitelere tarayıcıdan girmek için.', "Open sites your provider blocks, right in your browser."),
    points: [t('Sitelerin adresi sağlayıcına değil, şifreli bir servise sorulur', "Site addresses are looked up with an encrypted service, not your provider"), t('Engelli siteler kendiliğinden fark edilir ve açılır', "Blocked sites are noticed and opened automatically"), t('Tarayıcının LocalDNS\'i kullanıp kullanmadığı ana sayfada görünür', "The home screen shows whether your browser is using LocalDNS"), t('Açamadığı: adresinden tamamen kapatılmış siteler', "Can't open: sites blocked by their whole address")] },
];

// Kademeli yarış örneği (ms): her satır bir deneme
export const RACE = [
  { name: t('Adı bölme', "Split the name"), start: 0, end: 52, res: t('kesildi', "cut"), cut: true },
  { name: t('Parçalara ayırma', "Split into pieces"), start: 52, end: 101, res: t('kesildi', "cut"), cut: true },
  { name: t('Sırayı değiştirme', "Change the order"), start: 101, end: 230, res: t('durduruldu', "stopped") },
  { name: t('Ek harf', "Extra letter"), start: 150, end: 212, res: t('açıldı', "opened"), win: true },
];

export const SITETEST = [
  [t("Sağlayıcının DNS'i", "Provider's DNS"), '195.175.254.2', 'bad'],
  [t('Güvenli DNS', "Secure DNS"), '104.18.12.33', ''],
  [t('Siteye bağlantı', "Connection to site"), t('bağlandı · 48 ms', "connected · 48 ms"), 'ok'],
  [t('TLS kaydı bölme', "TLS record split"), t('bağlantı kesildi', "connection reset"), 'bad'],
  [t('TCP bölme', "TCP split"), t('bağlantı kesildi', "connection reset"), 'bad'],
  [t('Acil veri (ilk bayt)', "Urgent data (first byte)"), t('açıldı · 61 ms', "opened · 61 ms"), 'ok'],
  [t('Acil veri (ad içinde)', "Urgent data (inside name)"), t('açıldı · 63 ms', "opened · 63 ms"), 'ok'],
  [t('Yöntemsiz (doğrudan)', "No method (direct)"), t('bağlantı kesildi', "connection reset"), 'bad'],
];

// Ayarlardaki diğer özellikler: hepsi isteğe bağlı, açılışta başlatma varsayılan olarak kapalı
export const FEAT_CATS = [
  { id: 'baglanti', label: t('Bağlantı', "Connection") },
  { id: 'kullanim', label: t('Kullanım', "Everyday use") },
  { id: 'araclar', label: t('Araçlar', "Tools") },
  { id: 'platform', label: t('Platformlar', "Platforms") },
];

export const FEATURES = [
  { icon: 'block', cat: 'araclar', title: t('Reklam ve zararlı site engeli', "Ad and malicious-site blocking"), text: t('İstersen reklamları, seni takip eden servisleri ve bilinen dolandırıcı siteleri engeller. Listeler açınca indirilir, haftada bir yenilenir; ikisinin ayrı anahtarı var.', "If you want, it blocks ads, trackers and known scam sites. The lists are downloaded when you turn them on and refreshed weekly; each has its own switch.") },
  { icon: 'scan', cat: 'araclar', title: t('Site testi', "Site test"), text: t('Bir sitenin adını yaz: neden açılmadığını ve hangi yolla açılabildiğini sade bir cümleyle söyler.', "Type a site's name: it tells you in plain words why it doesn't open and which way gets it open.") },
  { icon: 'power', cat: 'kullanim', title: t('Açılışta başlat', "Start at boot"), text: t('İstersen Windows açılınca saatin yanında başlar, uygulama açılınca da bağlanır. Varsayılan olarak kapalıdır: LocalDNS\'i sen açarsın.', "If you want, it starts next to the clock when Windows starts and connects when opened. It's off by default: you open LocalDNS yourself.") },
  { icon: 'bolt', cat: 'baglanti', title: t('En hızlı sunucu', "Fastest server"), text: t('"Hızı ölç" her sunucunun ne kadar hızlı cevap verdiğini gösterir. "Otomatik seç" açıksa her bağlanışta en hızlı ikisi kullanılır.', "\"Measure speed\" shows how fast each server answers. With \"Auto select\" on, the two fastest are used every time you connect.") },
  { icon: 'shield', cat: 'baglanti', title: t('Bağlantı uyarıları', "Connection alerts"), text: t('Bağlantı koparsa ve geri gelirse haber verir. Ayarını başka bir program bozarsa ya da telefonda arka planda durursa kendiliğinden düzeltir.', "Lets you know when the connection drops and comes back. If another program undoes its setting, or it stops in the background on your phone, it fixes itself.") },
  { icon: 'head', cat: 'baglanti', title: t('Ses doğrudan gider', "Voice goes direct"), text: t('Discord\'un ses sunucuları doğru adresten bulunur, sesli sohbet doğrudan bağlanır. Sese ve oyunlara dokunulmaz, bilgisayara ek bir şey kurulmaz; gecikme ana sayfada görünür.', "Discord's voice servers are found at the right address and voice connects directly. Voice and games are never touched and nothing extra is installed; your delay shows on the home screen.") },
  { icon: 'check', cat: 'araclar', title: t('Tek dokunuşla izin', "One-tap allow"), text: t('Loglar\'daki "Son engellenenler" listesi reklam engelleyicinin durdurduklarını gösterir. Bozulan site için "İzin ver"e basarsın, hemen açılır.', "The \"Recently blocked\" list in Logs shows what the ad blocker stopped. If a site breaks, press \"Allow\" and it opens right away.") },
  { icon: 'menu', cat: 'araclar', title: t('Sorun raporu', "Problem report"), text: t('Tek tuşla sürüm, sistem, ayarların özeti ve son kayıtlar kopyalanır. Gezdiğin siteler, izin verdiğin siteler ve kendi girdiğin sunucu adresi rapora girmez.', "One button copies the version, system, a summary of your settings and recent logs. Sites you visit, sites you allowed and any server address you entered are left out.") },
  { icon: 'phone', cat: 'platform', title: t('Ağa göre bağlan', "Connect by network"), text: t('Android\'de yalnızca Wi‑Fi\'de ya da yalnızca mobil veride çalışır, öbüründe duraklar. Bildirim engellenen reklam sayısını gösterir ve oradan tek dokunuşla kapatılır.', "On Android it can run only on Wi‑Fi or only on mobile data and pause on the other. The notification shows how many ads were blocked and turns it off with one tap.") },
  { icon: 'phone', cat: 'platform', title: t('Pil dostu', "Battery friendly"), text: t('Ekran kapalıyken Android\'de bildirim güncellenmez, ölçüm yapılmaz ve internet boşuna kullanılmaz; telefon gereksiz yere uyanmaz.', "With the screen off, Android doesn't update the notification, nothing is measured and the internet isn't used for nothing; your phone isn't woken up needlessly.") },
  { icon: 'scan', cat: 'araclar', title: t('İstatistik', "Statistics"), text: t('Son 7 günde engellenen reklam ve zararlı siteler, en çok engellenenler ve LocalDNS sayesinde açılan siteler. Sayılar yalnızca senin cihazında tutulur.', "Ads and malicious sites blocked in the last 7 days, the most blocked ones and the sites LocalDNS opened. Counts stay only on your device.") },
  { icon: 'apps', cat: 'platform', title: t('Seçtiğim uygulamalar', "Only chosen apps"), text: t('Android\'de yalnızca seçtiğin uygulamalar (ör. bir tarayıcı ve Discord) LocalDNS\'ten geçer; bankacılık gibi diğerleri hiç etkilenmez.', "On Android, only the apps you choose (e.g. a browser and Discord) go through LocalDNS; others, like banking apps, are not affected at all.") },
  { icon: 'globe', cat: 'kullanim', title: t('Açık tema ve 16 dil', "Light theme and 16 languages"), text: t('Koyu, açık ya da cihazına uyan görünüm. Uygulama Türkçe, İngilizce, İspanyolca, Almanca, Arapça, Çince, Japonca, Hintçe ve diğer çok konuşulan dillerde.', "Dark, light or match your device. The app is in Turkish, English, Spanish, German, Arabic, Chinese, Japanese, Hindi and other widely spoken languages.") },
  { icon: 'shield', cat: 'baglanti', title: t('Yedek yollar', "Backup routes"), text: t('Şifreli servis engellenirse kendiliğinden başka bir yola ya da başka bir servise geçer. Hiçbiri cevap vermezse internetin kesilmemesi için geçici olarak sağlayıcının servisini kullanır ve bunu söyler; şifreli servis geri gelince kendiliğinden döner.', "If the encrypted service is blocked, it switches to another route or another service by itself. If none answers, it temporarily uses your provider's service so your internet keeps working, and tells you; it switches back on its own when the encrypted service returns.") },
  { icon: 'bolt', cat: 'kullanim', title: t('Anlık hız', "Live speed"), text: t('Bağlıyken ana sayfada Discord\'un ve LocalDNS\'in açtığı sitelerin indirme / yükleme hızı küçük bir grafikle görünür.', "While connected, the home screen shows a small chart of the download / upload speed of Discord and the sites LocalDNS opened.") },
  { icon: 'pc', cat: 'platform', title: t('Linux ve macOS', "Linux and macOS"), text: t('Tek komutla kurulur ve başlar, uygulama tarayıcıda açılır. Bağlantıyı kesince bilgisayarın ayarları eski haline döner.', "It installs and starts with one command, and the app opens in your browser. When you disconnect, your computer's settings go back to how they were.") },
  { icon: 'check', cat: 'baglanti', title: t('Discord sorun giderici', "Discord troubleshooter"), text: t('Ana sayfadaki "Discord açılmıyor mu?" düğmesi Discord\'un sohbetini, resimlerini ve sesini sırayla dener; sorunun nerede olduğunu ve ne yapman gerektiğini sade bir cümleyle söyler.', "The \"Discord not opening?\" button on the home screen checks Discord's chat, images and voice in turn, and tells you in plain words where the problem is and what to do.") },
  { icon: 'bolt', cat: 'baglanti', title: t('İşe yarayanı hatırlar', "Remembers what works"), text: t('Hangi sitenin hangi yolla açıldığı her ağ için (ev Wi‑Fi\'ı, mobil veri, iş yeri) ayrı hatırlanır; uygulama yeniden açılınca ya da ağ değişince siteler ilk denemede açılır. Bir hafta kullanılmayan bilgi unutulur, Onarım hepsini sıfırlar.', "Which way opens which site is remembered separately for each network (home Wi‑Fi, mobile data, work), so sites open on the first try after a restart or a network change. Unused entries are forgotten after a week; Repair resets them all.") },
  { icon: 'phone', cat: 'platform', title: t('Android TV', "Android TV"), text: t('Aynı Android uygulaması TV\'lerde ve TV kutularında da çalışır: TV\'nin uygulama listesinde görünür, kumandanın yön tuşlarıyla kullanılır, geri tuşu açık pencereyi kapatır.', "The same Android app also runs on TVs and TV boxes: it shows up in the TV's app list, works with the remote's arrow keys, and the back button closes open windows.") },
  { icon: 'pc', cat: 'platform', title: t('Snapdragon dizüstüler', "Snapdragon laptops"), text: t('Snapdragon işlemcili Windows dizüstüler için ayrı kurulum dosyası (LocalDNS-Setup-arm64.exe): daha hızlı çalışır, pili daha az tüketir.', "A separate installer for Windows laptops with Snapdragon chips (LocalDNS-Setup-arm64.exe): faster and easier on the battery.") },
  { icon: 'undo', cat: 'kullanim', title: t('Her şeyi geri alır', "Undoes everything"), text: t("Bağlanınca yaptığı ayarlar; bağlantıyı kesince, Çıkış'ı seçince ya da Windows kapanırken geri alınır. Uygulama beklenmedik şekilde kapanırsa bir sonraki açılışta kendisi temizler.", "The settings it makes when you connect are undone when you disconnect, choose Exit or shut Windows down. If the app closes unexpectedly, it cleans up on the next start.") },
  { icon: 'tray', cat: 'kullanim', title: t('Saatin yanında', "Next to the clock"), text: t('Pencereyi kapatınca LocalDNS saatin yanına iner, bağlantı açık kalır. Simgeye sağ tıklayıp bağlanıp kesebilirsin. Linux ve macOS\'ta da üst ya da alt çubukta simgesi var.', "Closing the window sends LocalDNS next to the clock and the connection stays on. Right-click the icon to connect or disconnect. Linux and macOS get an icon in the menu bar or panel too.") },
  { icon: 'down', cat: 'kullanim', title: t('Kendini günceller', "Updates itself"), text: t("Sağ üstteki ışık yeşilse en son sürümdesin, turuncuysa yeni sürüm var: dokununca uygulamanın içinde indirilir, kontrol edilir ve kurulur. Windows, Android, Linux ve macOS'ta.", "A green light in the top right means you're up to date; orange means a new version is out: tap it and it's downloaded, checked and installed inside the app. On Windows, Android, Linux and macOS.") },
  { icon: 'pc', cat: 'platform', title: t('Kolay kurulum', "Simple installer"), text: t("LocalDNS-Setup.exe uygulamayı bilgisayara kurar ve Başlat menüsüne ekler; Ayarlar › Uygulamalar'dan kaldırınca bütün ayarlar geri alınır.", "LocalDNS-Setup.exe installs the app and adds it to the Start menu; uninstalling from Settings › Apps undoes every setting.") },
  { icon: 'copy', cat: 'araclar', title: t('Ayarları taşı', "Move your settings"), text: t('Ayarlarını bir dosyaya kaydet, başka bir bilgisayara ya da telefona aktar. Windows, Android, Linux ve macOS aynı dosyayı kullanır.', "Save your settings to a file and import them on another computer or phone. Windows, Android, Linux and macOS use the same file.") },
];

export const INSTALL = [
  { title: t('İndir', "Download"), text: t('LocalDNS-Setup.exe\'yi indir (Snapdragon işlemcili dizüstülerde ARM sürümünü).', "Download LocalDNS-Setup.exe (the ARM version on Snapdragon laptops).") },
  { title: t('Aç', "Open"), text: t('Dosyayı aç, Windows izin isteyince "Evet" de ve kurulumu onayla: Başlat menüsüne eklenir, Ayarlar › Uygulamalar\'dan kaldırılır.', "Open the file, answer \"Yes\" when Windows asks for permission and confirm: it's added to the Start menu and can be removed from Settings › Apps.") },
  { title: t('Bağlan', "Connect"), text: t("Güç düğmesine bas: Discord ve engelli siteler birlikte açılır. Discord'u ya da tarayıcıyı tamamen kapatıp yeniden aç.", "Press the power button: Discord and blocked sites open together. Fully close Discord or your browser and open it again.") },
];

export const ANDROID_INSTALL = [
  { title: t('İndir', "Download"), text: t('LocalDNS.apk dosyasını telefona indir ve aç; "bilinmeyen uygulamalar" izni sorulursa ver.', "Download LocalDNS.apk to your phone and open it; allow \"unknown apps\" if asked.") },
  { title: t('Bağlan', "Connect"), text: t('Düğmeye dokun ve Android\'in sorduğu bağlantı iznine (VPN) "Tamam" de. Verilerin başka birinin sunucusuna gitmez.', "Tap the button and accept Android's connection prompt (VPN). Your data never goes to anyone else's server.") },
  { title: t('Yeniden aç', "Reopen"), text: t("Discord'u son kullanılanlardan tamamen kapatıp yeniden aç.", "Fully close Discord from recent apps and open it again.") },
  { title: t('Android TV', "Android TV"), text: t('Aynı dosya TV\'ye de kurulur (ör. bir dosya yöneticisiyle). LocalDNS TV\'nin uygulama listesinde görünür, kumandayla kullanılır.', "The same file installs on a TV too (e.g. with a file manager). LocalDNS shows up in the TV's app list and works with the remote.") },
  { title: t('Güncelle', "Update"), text: t('Yeni sürüm çıkınca telefona bildirim gelir, sağ üstteki ışık da turuncu yanar. Dokun, "Bu sürümü kur" de: yeni sürüm uygulamanın içinde inip kurulur, yeniden indirmen gerekmez.', "When a new version is out you get a notification and the light in the top right turns orange. Tap it and choose \"Install this version\": it downloads and installs inside the app, nothing to download yourself.") },
];

// Şeffaflık: LocalDNS'in internete çıktığı her yer (kaynak kodundan; yeni bir bağlantı eklenirse burası da güncellenir)
export const TRANSPARENCY = {
  goes: [
    { icon: 'server', to: t('Seçtiğin şifreli adres servisi', "The encrypted address service you choose"), when: t('Bağlıyken, her site açılışında', "While connected, whenever a site opens"), what: t('Açılacak sitenin adı, şifreli olarak. Varsayılan Cloudflare; Google, Quad9, AdGuard ya da kendi seçtiğin. Bu servis sorulan adları görür, bu yüzden hangisi olacağını sen seçersin.', "The name of the site being opened, encrypted. Cloudflare by default; Google, Quad9, AdGuard or your own. That service sees those names, which is why you choose it.") },
    { icon: 'globe', to: t('İnternet sağlayıcın', "Your internet provider"), when: t('Bağlıyken', "While connected"), what: t('Bir sitenin engelli olup olmadığını anlamak için adı sorulur; sağlayıcın bunu LocalDNS olmadan da görür. Şifreli servise hiç ulaşılamazsa geçici olarak buraya sorulur ve uygulama bunu söyler.', "A site's name is asked here to tell whether it's blocked; your provider sees this without LocalDNS too. If the encrypted service can't be reached at all, it's asked here for a while and the app tells you.") },
    { icon: 'arrow', to: t('Açtığın siteler ve Discord', "The sites you open and Discord"), when: t('Her bağlantıda', "Every connection"), what: t('Bağlantı doğrudan siteye gider. Arada LocalDNS\'in ya da başka birinin sunucusu yoktur.', "Connections go straight to the site. There is no LocalDNS or third-party server in between.") },
    { icon: 'down', to: t('GitHub: yeni sürüm kontrolü', "GitHub: update check"), when: t('Uygulama açılınca ve birkaç saatte bir', "When the app opens and every few hours"), what: t('Yalnızca "yeni sürüm var mı?" sorusu. Sen onaylamadan hiçbir şey indirilmez.', "Only \"is there a new version?\". Nothing is downloaded without your OK.") },
    { icon: 'block', to: t('Reklam ve zararlı site listeleri', "Ad and malicious-site lists"), when: t('Yalnızca bu anahtarları açtıysan, haftada bir', "Only if you turned these on, weekly"), what: t('Listeler GitHub\'dan indirilir. Girdiğin siteler gönderilmez; karşılaştırma cihazında yapılır.', "Lists are downloaded from GitHub. The sites you visit are never sent; the check happens on your device.") },
    { icon: 'head', to: t('Discord ses sunucusu', "Discord voice server"), when: t('Bağlıyken', "While connected"), what: t('Ana sayfadaki gecikme ölçümü için çok küçük bir deneme mesajı.', "A tiny test message to measure the delay shown on the home screen.") },
    { icon: 'menu', to: t('GitHub hata kaydı', "GitHub issue"), when: t('Yalnızca "GitHub\'da bildir"e basarsan', "Only if you press \"Report on GitHub\""), what: t('Dolu bir form açılır; göndermeden önce okur, istediğini silersin.', "A pre-filled form opens; you read it and remove anything before sending.") },
  ],
  never: [t('Kullanım bilgisi', "Usage data"), t('Ziyaret ettiğin sitelerin listesi', "The list of sites you visit"), t('Cihaz ya da reklam kimliği', "Device or advertising IDs"), t('Otomatik hata raporu', "Automatic crash reports"), t('Hesap, e-posta, telefon numarası', "Account, email, phone number")],
  local: [t('Ayarların', "Your settings"), t('Son 7 günün sayıları (İstatistik)', "The last 7 days of counts (Statistics)"), t('Hangi sitenin hangi yolla açıldığı', "Which way opens which site"), t('Kayıtlar (Loglar)', "Logs")],
  site: t('Bu site Vercel\'de barınır: çerez, takip aracı ve reklam yok; yazı tipleri de siteyle birlikte gelir.', "This site is hosted on Vercel: no cookies, trackers or ads; fonts are served with the site."),
};

// Neyle yapıldı: her parçanın dili / aracı (Şeffaflık bölümünde)
export const STACK = [
  { part: t('Motor (DNS, engel aşma)', 'Engine (DNS, unblocking)'), tech: 'Go', note: t('Her cihazda aynı kod', 'Same code on every device') },
  { part: t('Windows penceresi ve tepsi', 'Windows window and tray'), tech: 'Rust + Tauri', note: t("Arayüzü Windows'un WebView2'si çizer", "Drawn by Windows' WebView2") },
  { part: t('Arayüz', 'Interface'), tech: 'HTML, CSS, JavaScript', note: t("Windows, Linux ve macOS'ta aynı", 'Same on Windows, Linux and macOS') },
  { part: 'Android', tech: t('Java + Go motoru', 'Java + the Go engine'), note: t('Ağ yığını: gVisor', 'Network stack: gVisor') },
  { part: t('Bu site', 'This site'), tech: 'React + Vite', note: t("Vercel'de", 'On Vercel') },
];

export const LINUX_INSTALL = [
  { title: t('Kur', "Install"), text: t('Terminal\'e aşağıdaki komutu yapıştır: en son sürümü indirir, sağlam olduğunu kontrol eder ve kurar. Ya da tek dosyayı (LocalDNS-linux.run) indirip klasöründe sudo sh LocalDNS-linux.run yaz: her dağıtımda ve işlemcide (x86_64, ARM) çalışır.', "Paste the command below into a terminal: it downloads the latest version, checks it and installs it. Or download the single file (LocalDNS-linux.run) and type sudo sh LocalDNS-linux.run in its folder: it works on every distribution and CPU (x86_64, ARM).") },
  { title: t('Başlat', "Start"), text: t('sudo localdns yaz; uygulama tarayıcıda açılır. Kapattıysan yeniden açmak için yine sudo localdns.', "Type sudo localdns; the app opens in your browser. To reopen it later, type sudo localdns again.") },
  { title: t('Bağlan', "Connect"), text: t('Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca bilgisayarın ayarları eski haline döner. Ayarlar\'daki "Bilgisayar açılınca başlat" ile her açılışta kendiliğinden başlar.', "Press the button. Disconnecting or quitting with Ctrl+C puts your computer's settings back. \"Start when the computer starts\" in Settings starts it on its own at every boot.") },
];

export const MAC_INSTALL = [
  { title: t('Kur', "Install"), text: t('Terminal\'i aç, aşağıdaki komutu yapıştır (Apple Silicon ve Intel için tek dosya). Homebrew kullanıyorsan ikinci komut da olur.', "Open Terminal and paste the command below (one file for Apple Silicon and Intel). If you use Homebrew, the second command works too.") },
  { title: t('Başlat', "Start"), text: t('sudo localdns yaz; Mac şifreni ister, uygulama tarayıcıda açılır. Dosyayı tarayıcıyla indirdiysen klasöründe bir kez xattr -dr com.apple.quarantine . yaz (komutla ya da Homebrew ile kurunca gerekmez).', "Type sudo localdns; it asks for your Mac password and the app opens in your browser. If you downloaded the file with a browser, type xattr -dr com.apple.quarantine . once in its folder (not needed with the command or Homebrew).") },
  { title: t('Bağlan', "Connect"), text: t('Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca Mac\'in ayarları eski haline döner. Ayarlar\'daki "Bilgisayar açılınca başlat" ile her açılışta kendiliğinden başlar.', "Press the button. Disconnecting or quitting with Ctrl+C puts your Mac's settings back. \"Start when the computer starts\" in Settings starts it on its own at every boot.") },
];

export const INSTALL_CMD = 'curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh | sh';
export const BREW_CMD = 'brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS && brew install localdns';

export const REQS = [t('Windows 10 ya da 11, 64 bit', "Windows 10 or 11, 64-bit"), t("Microsoft Edge WebView2 (Windows'ta hazır gelir)", "Microsoft Edge WebView2 (built into Windows)"), t('Yönetici izni', "Administrator permission")];

// SSS grupları: "Tümü" ve üç başlık (sorular aşağıda cat ile bağlanır)
export const FAQ_CATS = [
  { id: 'all', label: t('Tümü', 'All') },
  { id: 'kurulum', label: t('Kurulum', 'Install') },
  { id: 'baglanti', label: t('Bağlantı', 'Connection') },
  { id: 'genel', label: t('Genel', 'General') },
];

export const FAQ = [
  { cat: 'kurulum', id: 'smartscreen', q: t('Windows "bilgisayarınızı korudu" diyor. Virüs mü?', "Windows says \"Windows protected your PC\". Is it a virus?"), a: t('Hayır. LocalDNS henüz ücretli bir dijital imzaya sahip olmadığı için Windows yeni ve az indirilen dosyalarda bu uyarıyı gösterir. "Ek bilgi"ye, sonra "Yine de çalıştır"a bas. Dosyalar herkesin görebildiği açık koddan GitHub\'da otomatik olarak hazırlanır; istersen sürüm sayfasındaki SHA256SUMS.txt ile kontrol edebilirsin.', "No. LocalDNS doesn't have a paid digital signature yet, so Windows shows this warning for new, rarely downloaded files. Click \"More info\", then \"Run anyway\". The files are built automatically on GitHub from code anyone can read; if you like, you can check them with SHA256SUMS.txt on the release page.") },
  { cat: 'kurulum', q: t('Telefonda, Linux\'ta ya da Mac\'te çalışıyor mu?', "Does it work on phones, Linux or Mac?"), a: t('Evet. Linux ve macOS\'ta tek komutla kurulur ya da tek dosya indirilir (Linux\'ta LocalDNS-linux.run, Mac\'te LocalDNS-macos.tar.gz; işlemci türü fark etmez). Uygulama tarayıcıda açılır, saatin yanında ya da menü çubuğunda bir simge de görünür; komutlar Kurulum bölümünde. Android sürümü de var (7.0 ve üstü). Telefonda yalnızca telefonun içinde çalışan bir VPN açar, verilerin başka bir sunucuya gitmez: Discord ve tarayıcı dahil bütün uygulamalar LocalDNS\'ten geçer; istersen Ayarlar\'dan yalnızca seçtiğin uygulamalarla sınırlayabilirsin. Sesli sohbet doğrudan gider.', "Yes. On Linux and macOS it installs with one command, or you download a single file (LocalDNS-linux.run on Linux, LocalDNS-macos.tar.gz on a Mac; any CPU). The app opens in your browser and an icon appears next to the clock or in the menu bar (commands are in the Install section). There's also an Android version (7.0 or later). On a phone it opens a VPN that runs only inside the phone, so your data doesn't go to another server: every app, Discord and your browser included, goes through LocalDNS, or only the apps you pick in Settings. Voice goes direct.") },
  { cat: 'genel', q: t('Bilgisayarı yavaşlatır mı? Ne kadar bellek kullanır?', 'Does it slow my computer down? How much memory does it use?'), a: t("Hayır, hafiftir. Windows'ta bağlıyken ve pencere kapalıyken (saatin yanında beklerken) toplam yaklaşık 60 MB bellek kullanır; bunun 10 MB kadarı bağlantıyı yapan kısımdır. Pencere açıkken arayüz için daha fazla kullanılır, pencereyi kapatınca bu bellek yeniden azaltılır. Ölçüm her değişiklikte GitHub'da otomatik yapılır. İşlemciyi yalnızca bir site açılırken çok kısa süre kullanır; oyunlara ve sese dokunmaz.", "No, it's light. On Windows, while connected with the window closed (waiting next to the clock), it uses about 60 MB of memory in total, about 10 MB of which is the part that makes the connections. With the window open the interface uses more; closing the window shrinks it again. This is measured automatically on GitHub on every change. It only uses the CPU briefly while a site opens and doesn't touch games or voice.") },
  { cat: 'baglanti', q: t('Bağlıyken oyunda (CS2 vb.) ping yükseliyor ya da kopma oluyor.', "My ping goes up or I lag in games (CS2 etc.) while connected."), a: t('LocalDNS sese ve oyunlara dokunmaz: yalnızca sitelerin doğru adresini bulur ve bağlantının ilk mesajını düzenler. Eski ses düzeltmesi (zapret) 2.0.29\'da tamamen kaldırıldı; bilgisayarında kaldıysa uygulama ilk açılışta onu kendisi siler. Sorun sürüyorsa uygulamayı güncelle.', "LocalDNS doesn't touch voice or games: it only finds the right address for sites and adjusts the first message of a connection. The old voice fix (zapret) was removed completely in 2.0.29; if it's still on your computer, the app removes it on first start. If it continues, update the app.") },
  { cat: 'baglanti', q: t('Discord uygulamasında ses hâlâ bağlanmıyor.', "Voice still doesn't connect in the Discord app."), a: t('Önce Discord\'u tamamen kapatıp (sağ alttaki simgeden "Discord\'dan çık") yeniden aç ve LocalDNS\'in bağlı olduğundan emin ol. Discord\'daki "Hizmet Kalitesi Yüksek Paket Önceliği" seçeneğini kapatmak da yardımcı olur.', "Fully quit Discord first (\"Quit Discord\" from the tray icon), open it again and make sure LocalDNS is connected. Turning off \"Enable Quality of Service High Packet Priority\" in Discord also helps.") },
  { cat: 'baglanti', q: t('Engelli bir site hâlâ açılmıyor.', "A blocked site still doesn't open."), a: t("Tarayıcıyı tamamen kapatıp yeniden aç. Tarayıcının kendi VPN'i ve \"güvenli DNS\" ayarı kapalı olmalı (açıksa LocalDNS ana sayfada hangi tarayıcıda açık olduğunu ve ayarın yerini gösterir). Ana sayfadaki Tarayıcı satırı \"Proxy'yi kullanıyor\" demeli. Sonra Ayarlar > Site testi'ne (Android'de Loglar sekmesinde) sitenin adını yaz: neden açılmadığını ve hangi yolun işe yaradığını söyler. \"Siteye bağlanılamıyor\" derse site adresinden tamamen kapatılmıştır; bunu LocalDNS aşamaz.", "Fully close and reopen your browser. Its own VPN and \"secure DNS\" setting should be off (if it's on, LocalDNS shows which browser and where the setting is on the home screen). The Browser row on the home screen should say \"Using the proxy\". Then type the site into Settings > Site test (the Logs tab on Android): it tells you why it doesn't open and which way works. If it says \"Can't connect to the site\", the site is blocked by its whole address, which LocalDNS can't get around.") },
  { cat: 'genel', q: t('Bir hata buldum, nasıl bildiririm?', "I found a bug. How do I report it?"), a: t('Uygulamada Loglar > Sorun raporu > "GitHub\'da bildir"e bas. Tarayıcıda GitHub açılır; sürüm, sistem, ayarların özeti ve son kayıtlar hazır doldurulmuş olur. Ne olduğunu birkaç cümleyle yazıp gönderirsin (GitHub hesabı gerekir). Gezdiğin siteler rapora girmez. Uygulama açılmıyorsa aşağıdaki "Sorun bildir" bağlantısını kullan.', "In the app, press Logs > Problem report > \"Report on GitHub\". GitHub opens in your browser with the version, system, a summary of your settings and recent logs filled in. Describe what happened in a few sentences and send it (a GitHub account is needed). The sites you visit aren't included. If the app won't open, use the \"Report a problem\" link below.") },
  { cat: 'genel', q: t('Reklam engelleyici her reklamı keser mi?', "Does the ad blocker stop every ad?"), a: t('Sitelerin ve uygulamaların çoğundaki reklamları ve takip servislerini keser. YouTube video reklamları ve Instagram/Facebook akışındaki reklamlar içerikle aynı yerden geldiği için kesilemez. Tarayıcıda "güvenli DNS" (Android\'de Ayarlar › Ağ › Özel DNS) açıksa tarayıcı LocalDNS\'i atlar; kapalı olmalı.', "It stops ads and trackers on most sites and apps. YouTube video ads and ads in the Instagram/Facebook feed come from the same place as the content, so they can't be blocked. If \"secure DNS\" is on in your browser (Settings › Network › Private DNS on Android), the browser skips LocalDNS; it should be off.") },
  { cat: 'kurulum', q: t('Nasıl güncellerim?', "How do I update?"), a: t('Uygulamanın sağ üstündeki ışık yeşilse en son sürümü kullanıyorsun, turuncu yanıyorsa yeni sürüm var. Işığa dokunup "Bu sürümü kur" de: yeni sürüm uygulamanın içinde indirilir, kontrol edilir ve kurulur; ayarların korunur. Android ilk seferde bir kez kurulum izni ister. Android\'de yeni sürüm çıkınca uygulama kapalıyken de bildirim gelir; istersen Ayarlar\'dan kapatabilirsin.', "A green light in the app's top right means you're up to date; orange means a new version is out. Tap it and choose \"Install this version\": it's downloaded, checked and installed inside the app, keeping your settings. Android asks for install permission once. On Android you also get a notification when a new version is out, even with the app closed; you can turn it off in Settings.") },
  { cat: 'kurulum', q: t('Antivirüs programım LocalDNS için uyarı veriyor ya da dosyayı siliyor.', 'My antivirus warns about LocalDNS or deletes the file.'), a: t('LocalDNS DNS ve proxy ayarlarını değiştirdiği ve henüz ücretli bir dijital imzası olmadığı için bazı antivirüsler onu sırf davranışından dolayı şüpheli sayabiliyor. Dosyayı yalnızca bu siteden ya da GitHub sürüm sayfasından indir: GitHub her dosyanın SHA-256 özetini sürüm sayfasında gösterir, uygulama kendini güncellerken de bu özeti kontrol eder. Kaynak kodun tamamı açık. Antivirüs dosyayı sildiyse onu geri yükleyip istisnalara ekleyebilirsin.', "LocalDNS changes DNS and proxy settings and doesn't have a paid digital signature yet, so some antivirus programs flag it just for how it behaves. Only download it from this site or the GitHub releases page: GitHub shows each file's SHA-256 digest there, and the app checks that digest when it updates itself. All the source code is public. If your antivirus deleted the file, you can restore it and add it to the exceptions.") },
  { cat: 'baglanti', q: t('LocalDNS kapandı ya da bilgisayar kapandı, şimdi internet çalışmıyor.', 'LocalDNS closed or my PC shut down, and now the internet doesn\'t work.'), a: t("LocalDNS'i yeniden aç: önceki çalışma düzgün kapanmadıysa geride kalan DNS ve proxy ayarlarını açılırken kendiliğinden temizler. Sonra istersen yeniden bağlan ya da saatin yanındaki simgeden Çıkış'ı seç. Uygulamayı Ayarlar › Uygulamalar'dan kaldırmak da bütün ayarları geri alır.", "Open LocalDNS again: if the last run didn't close properly, it cleans up the leftover DNS and proxy settings on startup. Then connect again, or choose Quit from the icon next to the clock. Uninstalling from Settings › Apps also undoes every setting.") },
  { cat: 'kurulum', q: t('Windows\'ta neden yönetici izni istiyor?', 'Why does it ask for administrator permission on Windows?'), a: t("Discord'un ve engelli sitelerin doğru adresini bulmak için Windows'un DNS ayarlarına kural ekler ve tarayıcıların proxy ayarını değiştirir; Windows bunlara yalnızca yönetici izniyle izin verir. Bağlantıyı kesince ya da çıkınca bu ayarlar eski haline döner.", "To find the right address for Discord and blocked sites it adds rules to Windows' DNS settings and changes the browser proxy setting; Windows only allows that with administrator permission. When you disconnect or quit, these settings go back to how they were.") },
  { cat: 'baglanti', q: t('Başka bir VPN ile birlikte kullanabilir miyim?', 'Can I use it together with another VPN?'), a: t("Android aynı anda yalnızca bir VPN'e izin verir: LocalDNS bağlanınca açık olan diğer VPN kapanır (LocalDNS'in bağlantısı telefonun içinde kalır, trafiğin başka bir sunucuya gitmez). Bilgisayarda bir VPN açıkken DNS'i o VPN yönetir; LocalDNS'i kullanırken diğer VPN'i kapat.", "Android only allows one VPN at a time: when LocalDNS connects, any other VPN turns off (LocalDNS's connection stays on your phone; your traffic doesn't go to another server). On a computer, an active VPN controls DNS; turn the other VPN off while using LocalDNS.") },
  { cat: 'kurulum', q: t('Nasıl tamamen kapatırım ya da kaldırırım?', "How do I fully quit or uninstall it?"), a: t("Saatin yanındaki simgeye sağ tıklayıp Çıkış'ı seç; bütün ayarlar geri alınır. Kaldırmak için Ayarlar › Uygulamalar'dan LocalDNS'i kaldır ya da uygulamada Ayarlar'daki \"Kaldır\"a bas. İnternet bozulursa Ayarlar'daki \"DNS'i onar\" düğmesini kullan.", "Right-click the icon next to the clock and choose Exit; every setting is undone. To uninstall, remove LocalDNS from Settings › Apps or press \"Uninstall\" in the app's Settings. If your internet breaks, use the \"Repair DNS\" button in Settings.") },
];
