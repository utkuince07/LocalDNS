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
  linux: REL + 'LocalDNS-linux-amd64.tar.gz', linuxArm: REL + 'LocalDNS-linux-arm64.tar.gz',
  deb: REL + 'LocalDNS-linux-amd64.deb', rpm: REL + 'LocalDNS-linux-amd64.rpm',
  mac: REL + 'LocalDNS-macos-arm64.tar.gz', macIntel: REL + 'LocalDNS-macos-amd64.tar.gz',
  github: REPO ? `https://github.com/${REPO}` : '',
  issue: REPO ? `https://github.com/${REPO}/issues/new?template=hata.yml` : '',
  discuss: REPO ? `https://github.com/${REPO}/issues/new?template=soru.yml` : '',
};

// Ziyaretçinin cihazına göre indirilecek dosya: Android'de APK, Linux'ta tar.gz (ARM'de arm64), Windows'ta kurulum dosyası (LocalDNS-Setup.exe).
// Mac'te Apple Silicon (arm64) dosyası; Intel için kurulum bölümünde ayrı bağlantı var. iPhone / iPad için
// sürüm yok: kurulum bölümüne gider.
export function myDownload(ua = typeof navigator !== 'undefined' ? navigator.userAgent : '') {
  const p = typeof navigator !== 'undefined' ? navigator.platform || '' : '';
  if (/Android/i.test(ua)) return { os: 'android', href: APP.apk, label: t('Android için indir', "Download for Android"), file: true };
  if (/iPhone|iPad|iPod/i.test(ua) || (/Macintosh/i.test(ua) && typeof navigator !== 'undefined' && navigator.maxTouchPoints > 1))
    return { os: 'ios', href: '#kurulum', label: t('Kurulum', "Install"), file: false };
  if (/Macintosh|Mac OS X/i.test(ua)) return { os: 'mac', href: APP.mac, label: t('macOS için indir', "Download for macOS"), file: true };
  if (/Linux|X11|CrOS/i.test(ua) && !/Windows/i.test(ua)) {
    const arm = /aarch64|arm64|armv8/i.test(ua + ' ' + p);
    return { os: 'linux', href: arm ? APP.linuxArm : APP.linux, label: t('Linux için indir', "Download for Linux"), file: true };
  }
  return { os: 'windows', href: APP.setup, label: t('Windows için indir', "Download for Windows"), file: true };
}

// Kurulum bölümüne in ve o sistemin sekmesini aç (Linux/macOS'ta komutlar orada)
export function goInstall(os) {
  if (typeof window === 'undefined') return;
  if (os) window.dispatchEvent(new CustomEvent('ld:os', { detail: os }));
  document.getElementById('kurulum')?.scrollIntoView();
  history.replaceState(null, '', '#kurulum');
}

export const NAV = [
  { id: 'nasil', label: t('Nasıl çalışır', "How it works") },
  { id: 'uygulama', label: t('Uygulama', "App") },
  { id: 'ozellikler', label: t('Özellikler', "Features") },
  { id: 'seffaflik', label: t('Şeffaflık', "Transparency") },
  { id: 'kurulum', label: t('Kurulum', "Install") },
  { id: 'sss', label: t('SSS', "FAQ") },
];

export const MODES = [
  { id: 'discord', icon: 'head', name: 'Discord',
    lead: t('Discord uygulaması, tarayıcıda Discord ve sesli sohbet.', "The Discord app, Discord in the browser, and voice chat."),
    points: [t('discord.com, discord.gg, discord.media ve diğer Discord adresleri', "discord.com, discord.gg, discord.media and other Discord addresses"), t('Ses doğrudan bağlanır; ses ve oyun paketlerine dokunulmaz', "Voice connects directly; voice and game traffic is never touched")] },
  { id: 'web', icon: 'globe', name: t('Engelli siteler', "Blocked sites"),
    lead: t('Erişim engeli konmuş sitelere tarayıcıdan girmek için.', "Open sites your provider blocks, right in your browser."),
    points: [t("Adresler sağlayıcının DNS'i yerine güvenli DNS'ten çözülür", "Addresses are resolved over secure DNS instead of your provider's DNS"), t('Engelli siteler kendiliğinden algılanır ve tünelden açılır', "Blocked sites are detected automatically and opened through the tunnel"), t('Tarayıcının LocalDNS\'i kullanıp kullanmadığı ana sayfada görünür', "The home screen shows whether your browser is using LocalDNS"), t('IP adresinden engellenen siteleri açamaz', "Can't open sites that are blocked by IP address")] },
];

// Kademeli yarış örneği (ms): her satır bir deneme
export const RACE = [
  { name: t('TLS kaydı bölme', "TLS record split"), start: 0, end: 52, res: t('kesildi', "reset"), cut: true },
  { name: t('TCP bölme', "TCP split"), start: 52, end: 101, res: t('kesildi', "reset"), cut: true },
  { name: t('Sıra bozma', "Disorder"), start: 101, end: 230, res: t('durduruldu', "stopped") },
  { name: t('Acil veri', "Urgent data"), start: 150, end: 212, res: 'ServerHello', win: true },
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
  { icon: 'block', cat: 'araclar', title: t('Reklam ve zararlı site engeli', "Ad and malicious-site blocking"), text: t('İstersen reklam, izleyici ve bilinen dolandırıcılık / oltalama sitelerini bağlanmadan önce DNS\'te keser. Listeler açınca indirilir, haftada bir yenilenir; ikisi ayrı anahtardır.', "If you want, it blocks ads, trackers and known scam / phishing sites in DNS before you connect. Lists are downloaded when you turn them on and refreshed weekly; each has its own switch.") },
  { icon: 'scan', cat: 'araclar', title: t('Site testi', "Site test"), text: t('Bir sitenin adresini yaz: sağlayıcının DNS\'iyle şifreli DNS\'i karşılaştırır, her bölme yöntemini dener ve engelin türünü sade bir cümleyle söyler.', "Type a site's address: it compares your provider's DNS with encrypted DNS, tries every split method and tells you the kind of block in plain words.") },
  { icon: 'power', cat: 'kullanim', title: t('Açılışta başlat', "Start at boot"), text: t('İstersen Windows açılınca tepside başlar, uygulama açılınca bağlanır. Anahtar varsayılan olarak kapalı: kapalıyken LocalDNS\'i sen açarsın.', "If you want, it starts in the tray when Windows starts and connects when opened. The switch is off by default: you open LocalDNS yourself.") },
  { icon: 'bolt', cat: 'baglanti', title: t('En hızlı DNS', "Fastest DNS"), text: t('"Hızı ölç" her DNS sunucusunun cevap süresini gösterir. "Otomatik seç" açıksa her bağlanışta en hızlı iki sunucu kullanılır.', "\"Measure speed\" shows each DNS server's response time. With \"Auto select\" on, the two fastest servers are used on every connect.") },
  { icon: 'shield', cat: 'baglanti', title: t('Bağlantı uyarıları', "Connection alerts"), text: t('Bağlantı koparsa ve geri gelirse bildirim gösterir. DNS kuralı başka bir program tarafından silinirse ya da telefonda motor durursa kendiliğinden yeniden kurar.', "Notifies you when the connection drops and comes back. If another program deletes the DNS rule, or the engine stops on your phone, it sets it up again by itself.") },
  { icon: 'head', cat: 'baglanti', title: t('Ses doğrudan gider', "Voice goes direct"), text: t('Discord ses sunucuları güvenli DNS ile bulunur, ses doğrudan bağlanır. Ses ve oyun paketlerine dokunulmaz, sürücü kurulmaz; gecikme ana sayfada ms olarak görünür.', "Discord voice servers are found over secure DNS and voice connects directly. Voice and game traffic is never touched and no driver is installed; latency shows on the home screen in ms.") },
  { icon: 'check', cat: 'araclar', title: t('Tek dokunuşla izin', "One-tap allow"), text: t('Loglar\'daki "Son engellenenler" listesi reklam engelleyicinin kestiği adresleri gösterir. Bozulan site için "İzin ver"e basarsın, yeniden bağlanmadan açılır.', "The \"Recently blocked\" list in Logs shows what the ad blocker stopped. If a site breaks, press \"Allow\" and it opens without reconnecting.") },
  { icon: 'menu', cat: 'araclar', title: t('Sorun raporu', "Problem report"), text: t('Tek tuşla sürüm, sistem, ayar özeti ve son kayıtlar panoya kopyalanır. Ziyaret ettiğin siteler, izin verdiğin siteler ve özel DNS adresin rapora girmez.', "One button copies the version, system, settings summary and recent logs to the clipboard. Sites you visit, sites you allowed and your custom DNS address are left out.") },
  { icon: 'phone', cat: 'platform', title: t('Ağa göre bağlan', "Connect by network"), text: t('Android\'de yalnızca Wi‑Fi\'de ya da yalnızca mobil veride çalışır, öbür ağda duraklar. Bildirim engellenen reklam sayısını gösterir ve oradan tek dokunuşla kesilir.', "On Android it can run only on Wi‑Fi or only on mobile data and pause on the other. The notification shows blocked ads and disconnects with one tap.") },
  { icon: 'phone', cat: 'platform', title: t('Pil dostu', "Battery friendly"), text: t('Ekran kapalıyken Android\'de bildirim güncellenmez, ölçüm yapılmaz ve bağlantı denetimi ağa ayrıca sorgu göndermez; bekleyen bağlantılar radyoyu uyandırmaz.', "With the screen off, Android doesn't update the notification, nothing is measured and the connection check sends no extra queries; idle connections don't wake the radio.") },
  { icon: 'scan', cat: 'araclar', title: t('İstatistik', "Statistics"), text: t('Son 7 günde engellenen reklam ve zararlı siteler, en çok engellenen adresler ve tünelden açılan siteler. Sayılar yalnızca senin cihazında tutulur.', "Ads and malicious sites blocked in the last 7 days, the most blocked addresses and sites opened through the tunnel. Counts stay only on your device.") },
  { icon: 'apps', cat: 'platform', title: t('Seçtiğim uygulamalar', "Only chosen apps"), text: t('Android\'de yalnızca seçtiğin uygulamalar (ör. bir tarayıcı ve Discord) LocalDNS\'ten geçer; bankacılık gibi diğerleri hiç etkilenmez.', "On Android, only the apps you choose (e.g. a browser and Discord) go through LocalDNS; others, like banking apps, are not affected at all.") },
  { icon: 'globe', cat: 'kullanim', title: t('Açık tema ve 16 dil', "Light theme and 16 languages"), text: t('Koyu, açık ya da sistemin temasına uyan görünüm. Arayüz Türkçe, İngilizce, İspanyolca, Almanca, Arapça, Çince, Japonca, Hintçe ve diğer çok konuşulan dillerde.', "Dark, light or follow the system. The interface is in Turkish, English, Spanish, German, Arabic, Chinese, Japanese, Hindi and other widely spoken languages.") },
  { icon: 'shield', cat: 'baglanti', title: t('Yedek DNS yolları', "Fallback DNS paths"), text: t('DoH engellenirse kendiliğinden DNS-over-TLS’e, IPv6’ya ya da başka bir güvenli DNS sağlayıcısına geçer. Hiçbiri cevap vermezse internet kesilmesin diye son çare olarak sağlayıcının DNS’ini kullanır ve bunu uyarıyla söyler; şifreli DNS geri gelince kendiliğinden döner.', "If DoH is blocked it switches to DNS-over-TLS, IPv6 or another secure DNS provider by itself. If none answers, it uses your provider's DNS as a last resort so the internet keeps working, and warns you; it switches back when encrypted DNS returns.") },
  { icon: 'bolt', cat: 'kullanim', title: t('Anlık hız', "Live speed"), text: t('Bağlıyken ana sayfada Discord\'un ve tünelden açılan sitelerin indirme / yükleme hızı küçük bir grafikle görünür.', "While connected, the home screen shows a small chart of Discord's and tunneled sites' download / upload speed.") },
  { icon: 'pc', cat: 'platform', title: t('Linux ve macOS', "Linux and macOS"), text: t('Terminal\'de sudo ./localdns ile başlar, arayüz tarayıcıda açılır. Sistemin DNS\'ini yönlendirir, kesince eski haline getirir.', "Starts with sudo ./localdns in a terminal and the interface opens in your browser. It redirects the system DNS and restores it when you disconnect.") },
  { icon: 'check', cat: 'baglanti', title: t('Discord sorun giderici', "Discord troubleshooter"), text: t('Ana sayfadaki "Discord açılmıyor mu?" düğmesi Discord\'un adreslerini, sohbet bağlantısını, resim sunucusunu ve ses sunucusunu sırayla dener; sorunun nerede olduğunu ve ne yapman gerektiğini sade bir cümleyle söyler.', "The \"Discord not opening?\" button on the home screen tests Discord's addresses, chat connection, image server and voice server in turn, and tells you in plain words where the problem is and what to do.") },
  { icon: 'bolt', cat: 'baglanti', title: t('Yöntemleri ağa göre hatırlar', "Remembers methods per network"), text: t('Hangi sitede hangi bölme yönteminin çalıştığı cihazda, her ağ (ev Wi‑Fi’ı, mobil veri, iş yeri) için ayrı saklanır; uygulama yeniden açılınca ya da başka bir sağlayıcıya geçince siteler yöntem aramadan, ilk denemede açılır. Bir hafta kullanılmayan bilgi unutulur, Onarım hepsini sıfırlar.', "Which split method works for which site is stored on your device separately for each network (home Wi‑Fi, mobile data, work), so sites open on the first try after a restart or a provider switch. Unused entries are forgotten after a week; Repair resets them all.") },
  { icon: 'phone', cat: 'platform', title: t('Android TV', "Android TV"), text: t('Aynı APK Android TV ve TV kutularında da çalışır: TV başlatıcısında görünür, kumandanın yön tuşlarıyla gezilir, geri tuşu açık pencereyi kapatır.', "The same APK also runs on Android TV and TV boxes: it shows up in the TV launcher, works with the remote's arrow keys, and the back button closes open dialogs.") },
  { icon: 'pc', cat: 'platform', title: t('Windows on ARM', "Windows on ARM"), text: t('Snapdragon işlemcili dizüstüler için ayrı ARM64 kurulumu (LocalDNS-Setup-arm64.exe): öykünme olmadan, daha hızlı ve daha az pille çalışır.', "A separate ARM64 installer for Snapdragon laptops (LocalDNS-Setup-arm64.exe): no emulation, faster and easier on the battery.") },
  { icon: 'undo', cat: 'kullanim', title: t('Her şeyi geri alır', "Undoes everything"), text: t("DNS kuralı ve proxy ayarı bağlanınca yazılır, çalıştığı her bağlanışta denetlenir. Bağlantıyı kesince, Çıkış'ı seçince ya da Windows kapanırken hepsi kaldırılır; program çökerse bir sonraki açılışta kendisi temizler.", "The DNS rule and proxy setting are written when you connect and checked every time. They are removed when you disconnect, choose Exit or shut Windows down; if the app crashes, it cleans up on the next start.") },
  { icon: 'tray', cat: 'kullanim', title: t('Sistem tepsisinde', "In the system tray"), text: t('Pencereyi kapatınca LocalDNS saatin yanındaki tepsiye iner, bağlantı açık kalır. Sağ tık menüsünden bağlanıp kesebilirsin. Linux ve macOS\'ta da tepside / menü çubuğunda simgesi var.', "Closing the window sends LocalDNS to the tray next to the clock and the connection stays on. Connect or disconnect from the right-click menu. Linux and macOS get a tray / menu bar icon too.") },
  { icon: 'down', cat: 'kullanim', title: t('Kendini günceller', "Updates itself"), text: t("Sağ üstteki ışık yeşilse en son sürümdesin, turuncuysa yeni sürüm var: dokununca uygulamanın içinde indirilir, doğrulanır ve kurulur. Windows, Android, Linux ve macOS'ta.", "A green light in the top right means you're up to date; orange means a new version is out: tap it and it's downloaded, verified and installed inside the app. On Windows, Android, Linux and macOS.") },
  { icon: 'pc', cat: 'platform', title: t('Kurulum isteğe bağlı', "Simple installer"), text: t("LocalDNS-Setup.exe programı Program Files'a kurar, Başlat menüsüne ekler; Ayarlar › Uygulamalar'dan kaldırılınca bütün ayarlar geri alınır.", "LocalDNS-Setup.exe installs to Program Files and adds a Start menu entry; uninstalling from Settings › Apps undoes every setting.") },
  { icon: 'copy', cat: 'araclar', title: t('Ayarları taşı', "Move your settings"), text: t('Ayarlarını bir dosyaya kaydet, başka bir bilgisayara ya da telefona aktar. Windows, Android, Linux ve macOS aynı dosyayı kullanır.', "Save your settings to a file and import them on another computer or phone. Windows, Android, Linux and macOS use the same file.") },
];

export const INSTALL = [
  { title: t('İndir', "Download"), text: t('LocalDNS-Setup.exe’yi indir (Snapdragon işlemcili dizüstülerde ARM64 kurulumu).', "Download LocalDNS-Setup.exe (the ARM64 installer on Snapdragon laptops).") },
  { title: t('Aç', "Open"), text: t('Setup’ı aç, yönetici iznine "Evet" de ve kurulumu onayla: Başlat menüsüne eklenir, Ayarlar › Uygulamalar’dan kaldırılır.', "Run Setup, answer \"Yes\" to the administrator prompt and confirm: it's added to the Start menu and can be removed from Settings › Apps.") },
  { title: t('Bağlan', "Connect"), text: t("Güç düğmesine bas: Discord ve engelli siteler birlikte açılır. Discord'u ya da tarayıcıyı tamamen kapatıp yeniden aç.", "Press the power button: Discord and blocked sites open together. Fully close Discord or your browser and open it again.") },
];

export const ANDROID_INSTALL = [
  { title: t('İndir', "Download"), text: t('LocalDNS.apk dosyasını telefona indir ve aç; "bilinmeyen uygulamalar" izni sorulursa ver.', "Download LocalDNS.apk to your phone and open it; allow \"unknown apps\" if asked.") },
  { title: t('Bağlan', "Connect"), text: t('Düğmeye dokun ve Android\'in VPN onayına "Tamam" de. Trafik telefondan dışarı gitmez.', "Tap the button and accept Android's VPN prompt. Traffic never leaves your phone through anyone else's server.") },
  { title: t('Yeniden aç', "Reopen"), text: t("Discord'u son kullanılanlardan tamamen kapatıp yeniden aç.", "Fully close Discord from recent apps and open it again.") },
  { title: t('Android TV', "Android TV"), text: t('Aynı APK TV\'de de kurulur (ör. bir dosya yöneticisiyle). LocalDNS TV başlatıcısında görünür; kumandanın yön tuşlarıyla gezilir.', "The same APK installs on a TV too (e.g. with a file manager). LocalDNS appears in the TV launcher and works with the remote's arrow keys.") },
  { title: t('Güncelle', "Update"), text: t('Yeni sürüm çıkınca telefona bildirim gelir, sağ üstteki ışık da turuncu yanar. Dokun, "Bu sürümü kur" de: yeni sürüm uygulamanın içinde inip kurulur, APK indirmen gerekmez.', "When a new version is out you get a notification and the light in the top right turns orange. Tap it and choose \"Install this version\": it downloads and installs inside the app, no APK needed.") },
];

// Şeffaflık: LocalDNS'in internete çıktığı her yer (kaynak kodundan; yeni bir bağlantı eklenirse burası da güncellenir)
export const TRANSPARENCY = {
  goes: [
    { icon: 'server', to: t('Seçtiğin güvenli DNS sağlayıcısı', "The secure DNS provider you choose"), when: t('Bağlıyken, her adres çözümünde', "While connected, for each lookup"), what: t('Çözülecek site adı, şifreli. Varsayılan Cloudflare; Google, Quad9, AdGuard ya da kendi adresin. Sağlayıcı sorulan adları görür, bu yüzden sunucuyu sen seçersin.', "The site name being looked up, encrypted. Cloudflare by default; Google, Quad9, AdGuard or your own. The provider sees those names, which is why you choose it.") },
    { icon: 'globe', to: t('İnternet sağlayıcının DNS\'i', "Your internet provider's DNS"), when: t('Bağlıyken', "While connected"), what: t('Bir adın engelli olup olmadığını anlamak için site adı sorulur; sağlayıcının LocalDNS olmadan da gördüğü bilgidir. Şifreli DNS\'e hiç ulaşılamazsa geçici olarak buraya sorulur ve uygulama bunu söyler.', "Asked for a site name to tell whether it's blocked; your provider sees this without LocalDNS too. If encrypted DNS can't be reached at all, lookups temporarily go here and the app tells you.") },
    { icon: 'arrow', to: t('Açtığın siteler ve Discord', "The sites you open and Discord"), when: t('Her bağlantıda', "Every connection"), what: t('Bağlantı doğrudan siteye gider. Arada LocalDNS\'in ya da başka birinin sunucusu yoktur.', "Connections go straight to the site. There is no LocalDNS or third-party server in between.") },
    { icon: 'down', to: t('GitHub: yeni sürüm denetimi', "GitHub: update check"), when: t('Uygulama açılınca ve birkaç saatte bir', "When the app opens and every few hours"), what: t('Yalnızca "yeni sürüm var mı?" sorusu. Sen onaylamadan hiçbir şey indirilmez.', "Only \"is there a new version?\". Nothing is downloaded without your OK.") },
    { icon: 'block', to: t('Reklam ve zararlı site listeleri', "Ad and malicious-site lists"), when: t('Yalnızca bu anahtarları açtıysan, haftada bir', "Only if you turned these on, weekly"), what: t('Listeler GitHub\'dan indirilir. Girdiğin siteler gönderilmez; eşleştirme cihazında yapılır.', "Lists are downloaded from GitHub. The sites you visit are never sent; matching happens on your device.") },
    { icon: 'head', to: t('Discord ses sunucusu', "Discord voice server"), when: t('Bağlıyken', "While connected"), what: t('Ana sayfadaki gecikme (ms) için küçük bir ölçüm paketi.', "A small probe for the latency (ms) on the home screen.") },
    { icon: 'menu', to: t('GitHub hata kaydı', "GitHub issue"), when: t('Yalnızca "GitHub\'da bildir"e basarsan', "Only if you press \"Report on GitHub\""), what: t('Dolu bir form açılır; göndermeden önce okur, istediğini silersin.', "A pre-filled form opens; you read it and remove anything before sending.") },
  ],
  never: [t('Kullanım istatistiği ya da telemetri', "Usage statistics or telemetry"), t('Ziyaret ettiğin sitelerin listesi', "The list of sites you visit"), t('Cihaz ya da reklam kimliği', "Device or advertising IDs"), t('Otomatik çökme raporu', "Automatic crash reports"), t('Hesap, e-posta, telefon numarası', "Account, email, phone number")],
  local: [t('Ayarların', "Your settings"), t('Son 7 günün sayıları (İstatistik)', "The last 7 days of counts (Statistics)"), t('Hangi sitede hangi bölme yönteminin çalıştığı', "Which split method works for which site"), t('Kayıtlar (Loglar)', "Logs")],
  site: t('Bu site Vercel\'de durur: çerez, analiz aracı ve reklam yok; yazı tipleri de siteyle birlikte gelir.', "This site is hosted on Vercel: no cookies, analytics or ads; fonts are served with the site."),
};

export const LINUX_INSTALL = [
  { title: t('Kur', "Install"), text: t('Terminal\'e aşağıdaki komutu yapıştır: en son sürümü indirir, SHA-256 özetini doğrular ve /usr/local/bin/localdns olarak kurar. Ubuntu / Debian\'da .deb, Fedora\'da .rpm paketini de kurabilirsin: LocalDNS program menüsüne eklenir, paket yöneticisiyle kaldırılır.', "Paste the command below into a terminal: it downloads the latest version, checks its SHA-256 and installs it as /usr/local/bin/localdns. On Ubuntu / Debian you can install the .deb, on Fedora the .rpm: LocalDNS is added to the app menu and removed with the package manager.") },
  { title: t('Başlat', "Start"), text: t('sudo localdns çalıştır; arayüz tarayıcıda açılır. Kapattıysan yeniden açmak için yine sudo localdns.', "Run sudo localdns; the interface opens in your browser. To reopen it later, run sudo localdns again.") },
  { title: t('Bağlan', "Connect"), text: t('Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca sistemin DNS ayarı eski haline döner. Ayarlar\'daki "Bilgisayar açılınca başlat" ile her açılışta arka planda başlar.', "Press the button. Disconnecting or quitting with Ctrl+C restores the system DNS. \"Start when the computer starts\" in Settings runs it in the background at every boot.") },
];

export const MAC_INSTALL = [
  { title: t('Kur', "Install"), text: t('Terminal\'i aç, aşağıdaki komutu yapıştır (Apple Silicon ve Intel\'i kendisi seçer). Homebrew kullanıyorsan ikinci komut da olur.', "Open Terminal and paste the command below (it picks Apple Silicon or Intel by itself). If you use Homebrew, the second command works too.") },
  { title: t('Başlat', "Start"), text: t('sudo localdns — Mac şifreni ister, arayüz tarayıcıda açılır. Dosyayı tarayıcıyla indirdiysen klasörde bir kez xattr -dr com.apple.quarantine . de (komutla ya da Homebrew ile kurunca gerekmez).', "sudo localdns — asks for your Mac password and the interface opens in your browser. If you downloaded the file with a browser, run xattr -dr com.apple.quarantine . once in its folder (not needed with the command or Homebrew).") },
  { title: t('Bağlan', "Connect"), text: t('Düğmeye bas. Kesince ya da Ctrl+C ile kapatınca Wi‑Fi/Ethernet DNS ayarı eski haline döner. Ayarlar\'daki "Bilgisayar açılınca başlat" ile her açılışta arka planda başlar.', "Press the button. Disconnecting or quitting with Ctrl+C restores the Wi‑Fi/Ethernet DNS. \"Start when the computer starts\" in Settings runs it in the background at every boot.") },
];
export const INSTALL_CMD = 'curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh | sh';
export const BREW_CMD = 'brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS && brew install localdns';

export const REQS = [t('Windows 10 ya da 11, 64 bit (x64 ya da ARM64)', "Windows 10 or 11, 64-bit (x64 or ARM64)"), t("Microsoft Edge WebView2 (Windows'ta hazır gelir)", "Microsoft Edge WebView2 (built into Windows)"), t('Yönetici izni', "Administrator permission")];

export const FAQ = [
  { id: 'smartscreen', q: t('Windows "bilgisayarınızı korudu" diyor. Virüs mü?', "Windows says \"Windows protected your PC\". Is it a virus?"), a: t('Hayır. LocalDNS henüz bir kod imzalama sertifikasıyla imzalanmadığı için Windows yeni ve az indirilen dosyalarda bu uyarıyı (SmartScreen) gösterir. "Ek bilgi"ye, sonra "Yine de çalıştır"a bas. Dosyalar GitHub Actions ile bu depodaki açık koddan derlenir; sürüm sayfasındaki SHA256SUMS.txt ile doğrulayabilirsin.', "No. LocalDNS isn't signed with a code signing certificate yet, so Windows shows this warning (SmartScreen) for new, rarely downloaded files. Click \"More info\", then \"Run anyway\". The files are built by GitHub Actions from the open code in this repository; you can verify them with SHA256SUMS.txt on the release page.") },
  { q: t('Telefonda, Linux\'ta ya da Mac\'te çalışıyor mu?', "Does it work on phones, Linux or Mac?"), a: t('Evet. Linux ve macOS\'ta tek komutla kurup sudo localdns ile başlatırsın, arayüz tarayıcıda açılır; komutlar Kurulum bölümünde. Android sürümü de var (7.0 ve üstü). Telefonda yalnızca kendi içinde çalışan bir yerel VPN açar: Discord ve tarayıcı dahil bütün uygulamalar LocalDNS\'ten geçer; istersen Ayarlar\'dan yalnızca seçtiğin uygulamalarla sınırlayabilirsin. Ses doğrudan gider.', "Yes. On Linux and macOS you install with one command and start with sudo localdns; the interface opens in your browser (commands are in the Install section). There's also an Android version (7.0 or later). On a phone it opens a local VPN that runs only on the device: every app, Discord and your browser included, goes through LocalDNS, or only the apps you pick in Settings. Voice goes direct.") },
  { q: t('Bağlıyken oyunda (CS2 vb.) ping yükseliyor ya da paket kaybı oluyor.', "My ping goes up or I get packet loss in games (CS2 etc.) while connected."), a: t('LocalDNS ses ve oyun paketlerine dokunmaz: yalnızca DNS sorularını ve HTTPS bağlantılarının ilk paketini işler. 2.0.29 ile eski ses düzeltmesi (zapret) tamamen kaldırıldı; kurulu kaldıysa uygulama onu ilk açılışta durdurup siler. Bağlıyken yapılan denetim de Windows\'un DNS önbelleğini boşaltmaz. Sorun sürüyorsa uygulamayı güncelle.', "LocalDNS doesn't touch voice or game traffic: it only handles DNS lookups and the first packet of HTTPS connections. The old voice fix (zapret) was removed completely in 2.0.29; if it's still installed, the app stops and removes it on first start. The checks while connected don't flush Windows' DNS cache either. If it continues, update the app.") },
  { q: t('Discord uygulamasında ses hâlâ bağlanmıyor.', "Voice still doesn't connect in the Discord app."), a: t('Önce Discord\'u tamamen kapatıp (sağ alttaki simgeden "Discord\'dan çık") yeniden aç ve LocalDNS\'in bağlı olduğundan emin ol. Discord\'daki "Hizmet Kalitesi Yüksek Paket Önceliği" seçeneğini kapatmak da yardımcı olur.', "Fully quit Discord first (\"Quit Discord\" from the tray icon), open it again and make sure LocalDNS is connected. Turning off \"Enable Quality of Service High Packet Priority\" in Discord also helps.") },
  { q: t('Engelli bir site hâlâ açılmıyor.', "A blocked site still doesn't open."), a: t("Tarayıcıyı tamamen kapatıp yeniden aç; tarayıcının kendi VPN'i ve \"DNS-over-HTTPS / güvenli DNS\" ayarı kapalı olsun (açıksa LocalDNS ana sayfada hangi tarayıcıda açık olduğunu ve ayar sayfasını gösterir). Ana sayfadaki Tarayıcı satırı \"Proxy'yi kullanıyor\" demeli. Sonra Ayarlar > Site testi'ne (Android'de Loglar sekmesinde) sitenin adresini yaz: engelin türünü ve hangi yöntemin çalıştığını söyler. \"Siteye bağlanılamıyor\" derse site IP adresinden engellenmiştir; bunu LocalDNS aşamaz.", "Fully close and reopen your browser; its own VPN and \"DNS-over-HTTPS / secure DNS\" setting should be off (if it's on, LocalDNS shows which browser and its settings page on the home screen). The Browser row on the home screen should say \"Using the proxy\". Then type the site into Settings > Site test (the Logs tab on Android): it tells you the kind of block and which method works. If it says \"Can't connect to the site\", the site is blocked by IP address, which LocalDNS can't get around.") },
  { q: t('Bir hata buldum, nasıl bildiririm?', "I found a bug. How do I report it?"), a: t('Uygulamada Loglar > Sorun raporu > "GitHub\'da bildir"e bas. Tarayıcıda GitHub açılır ve sürüm, sistem, ayarların özeti ve son kayıtlar hazır doldurulmuş olur; ne olduğunu birkaç cümleyle yazıp gönderirsin (GitHub hesabı gerekir). Ziyaret ettiğin siteler rapora girmez. Uygulama açılmıyorsa aşağıdaki "Sorun bildir" bağlantısını kullan.', "In the app, press Logs > Problem report > \"Report on GitHub\". GitHub opens in your browser with the version, system, settings summary and recent logs filled in; describe what happened in a few sentences and submit (a GitHub account is needed). The sites you visit aren't included. If the app won't open, use the \"Report a problem\" link below.") },
  { q: t('Reklam engelleyici her reklamı keser mi?', "Does the ad blocker stop every ad?"), a: t('Sitelerin ve uygulamaların çoğundaki reklam ve izleyicileri keser, çünkü onları sunan adreslere bağlanılamaz. YouTube video reklamları ve Instagram/Facebook akışındaki reklamlar içerikle aynı adresten geldiği için kesilemez. Tarayıcıda "güvenli DNS" (Android\'de Ayarlar › Ağ › Özel DNS) açıksa tarayıcı LocalDNS\'i atlar; kapalı olmalı.', "It stops ads and trackers on most sites and apps, because the addresses serving them can't be reached. YouTube video ads and ads in the Instagram/Facebook feed come from the same address as the content, so they can't be blocked. If \"secure DNS\" is on in your browser (Settings › Network › Private DNS on Android), the browser bypasses LocalDNS; it should be off.") },
  { q: t('Nasıl güncellerim?', "How do I update?"), a: t('Uygulamanın sağ üstündeki ışık yeşilse en son sürümü kullanıyorsun, turuncu yanıyorsa yeni sürüm var. Işığa dokunup "Bu sürümü kur" de: sürüm uygulamanın içinde indirilir, sağlama toplamıyla doğrulanır ve kurulur; ayarların korunur. Android ilk seferde bir kez kurulum izni ister. Android\'de yeni sürüm çıkınca uygulama kapalıyken de bildirim gelir; istersen Ayarlar\'dan kapatabilirsin.', "A green light in the app's top right means you're up to date; orange means a new version is out. Tap it and choose \"Install this version\": it's downloaded inside the app, verified with its checksum and installed, keeping your settings. Android asks for install permission once. On Android you also get a notification when a new version is out, even with the app closed; you can turn it off in Settings.") },
  { q: t('Nasıl tamamen kapatırım ya da kaldırırım?', "How do I fully quit or uninstall it?"), a: t("Tepsi simgesine sağ tıklayıp Çıkış'ı seç; bütün kurallar geri alınır. Kaldırmak için Ayarlar › Uygulamalar'dan LocalDNS'i kaldır ya da uygulamada Ayarlar'daki \"Kaldır\"a bas. İnternet bozulursa Ayarlar'daki \"DNS'i onar\" düğmesini kullan.", "Right-click the tray icon and choose Exit; every rule is undone. To uninstall, remove LocalDNS from Settings › Apps or press \"Uninstall\" in the app's Settings. If your internet breaks, use the \"Repair DNS\" button in Settings.") },
];
