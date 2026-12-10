// Sitedeki bütün metinler: yalnızca uygulamanın gerçekten yaptıkları.
// Pages derlemesinde VITE_REPO=kullanıcı/depo verilir; indirmeler GitHub Releases'tan gelir.
const REPO = import.meta.env.VITE_REPO || '';
const REL = REPO ? `https://github.com/${REPO}/releases/latest/download/` : '';
export const APP = {
  // Sürüm adı Pages derlemesinde son GitHub sürümünden alınır
  version: (import.meta.env.VITE_VERSION || 'v2.0.1').replace(/^v/, ''), os: 'Windows 10 ve 11 (64 bit)',
  file: REL + 'LocalDNS.zip', apk: REL + 'LocalDNS.apk', apkOs: 'Android 7.0 ve üstü',
  github: REPO ? `https://github.com/${REPO}` : '',
};

export const NAV = [
  { id: 'nasil', label: 'Nasıl çalışır' },
  { id: 'modlar', label: 'Modlar' },
  { id: 'ses', label: 'Ses' },
  { id: 'kurulum', label: 'Kurulum' },
  { id: 'sss', label: 'SSS' },
];

export const MODES = [
  { id: 'discord', icon: 'head', name: 'Discord', short: 'Sadece Discord, ses dahil',
    lead: 'Discord uygulaması ve sesli sohbet için.',
    points: ['discord.com, discord.gg, discord.media ve diğer Discord adresleri', 'Ses doğrudan gider; gerekirse ses aşması bu modda açılabilir'],
    tag: 'Yönetici izni ister' },
  { id: 'oyun', icon: 'pad', name: 'Oyun', short: 'Seçtiğin oyun adresleri',
    lead: 'Engellenen bir oyunun giriş ya da başlatıcı adresi için.',
    points: ["Ayarlar'dan eklediğin adresler (ör. riotgames.com), alt alan adlarıyla", 'En fazla 100 adres'],
    tag: 'Yönetici izni ister' },
  { id: 'web', icon: 'globe', name: 'Web', short: 'Yalnızca tarayıcı',
    lead: "Yalnızca tarayıcı için; DNS'e hiç dokunmaz.",
    points: ["Discord ve oyun adreslerin tarayıcıda yerel proxy'den geçer", 'Firefox\'ta "Sistem proxy ayarlarını kullan" seçili olmalı'],
    tag: 'İzin istemez' },
];

export const STEPS = [
  { title: 'Güvenli DNS', text: "Discord adresleri sağlayıcının DNS'i yerine şifreli DNS (1.1.1.1) üzerinden çözülür." },
  { title: 'Engeli aşan bağlantı', text: 'Bağlantının ilk paketi bölünerek gönderilir; LocalDNS her sunucu için çalışan yöntemi öğrenir ve hatırlar.' },
  { title: 'Doğrudan ses', text: 'Ses sunucuları güvenli DNS ile bulunur ve ses doğrudan gider. Yine de bağlanmazsa isteğe bağlı UDP aşması (zapret) açılabilir.' },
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
  { icon: 'tray', title: 'Sistem tepsisinde', text: 'Pencereyi kapatınca LocalDNS saatin yanındaki tepsiye iner, bağlantı açık kalır. Simgeye tıklayınca pencere geri gelir; sağ tık menüsünden bağlanıp kesebilirsin.' },
  { icon: 'undo', title: 'Her şeyi geri alır', text: "Bağlantıyı kesince, Çıkış'ı seçince ya da Windows kapanırken eklediği bütün kuralları kaldırır. Program çökerse bir sonraki açılışta kendisi temizler." },
  { icon: 'shield', title: 'Kurulum yok', text: 'Tek bir .exe dosyası; kurulum sihirbazı yok. Ayarlar ve kayıtlar yalnızca kendi klasöründe durur, ses aşmasının sürücüsü de yalnızca LocalDNS çalışırken kullanılır.' },
];

export const INSTALL = [
  { title: 'İndir', text: 'LocalDNS.zip dosyasını indir.' },
  { title: 'Çıkar', text: 'Zip\'e sağ tıkla, "Tümünü ayıkla"yı seç.' },
  { title: 'Aç', text: 'LocalDNS.exe\'ye çift tıkla, yönetici iznine "Evet" de.' },
  { title: 'Bağlan', text: "Modu seç, büyük güç düğmesine bas. Discord'u tamamen kapatıp yeniden aç." },
];

export const ANDROID_INSTALL = [
  { title: 'İndir', text: 'LocalDNS.apk dosyasını telefona indir ve aç; "bilinmeyen uygulamalar" izni sorulursa ver.' },
  { title: 'Bağlan', text: 'Discord modunu seç, düğmeye dokun ve Android\'in VPN onayına "Tamam" de. Trafik telefondan dışarı gitmez.' },
  { title: 'Yeniden aç', text: "Discord'u son kullanılanlardan tamamen kapatıp yeniden aç." },
];

export const REQS = ['Windows 10 ya da 11, 64 bit', "Microsoft Edge WebView2 (Windows'ta hazır gelir)", 'Discord ve Oyun modları için yönetici izni'];

export const FAQ = [
  { q: 'Telefonda da çalışıyor mu?', a: 'Evet, Android sürümü var (7.0 ve üstü). Telefonda yalnızca kendi içinde çalışan bir yerel VPN açar: Discord modunda yalnızca Discord uygulaması, "Tüm uygulamalar" modunda tarayıcı da LocalDNS\'ten geçer. Ses doğrudan gider.' },
  { q: "Antivirüs zapret'i engelledi, ne yapmalıyım?", a: 'Windows Defender, zapret\'in kullandığı WinDivert sürücüsünü "HackTool" diye işaretleyebilir; bu bir yanlış alarmdır. Uygulamada çıkan "Defender istisnası ekle ve yeniden indir" düğmesine bas. Düğme yalnızca LocalDNS\'in zapret klasörünü istisnaya ekler.' },
  { q: 'Discord uygulamasında ses hâlâ bağlanmıyor.', a: 'Önce Discord\'u tamamen kapatıp yeniden aç. Olmazsa Ayarlar\'dan ses aşmasını (zapret) aç; yine olmazsa sıradaki yöntemi seç ve ses kanalına yeniden gir. Discord\'daki "Hizmet Kalitesi Yüksek Paket Önceliği" seçeneğini kapatmak da yardımcı olur.' },
  { q: 'Bilgisayarımın DNS ayarı değişiyor mu?', a: "Hayır. Discord ve Oyun modlarında Windows'a yalnızca seçili adresler için kural eklenir; Web modunda ise yalnızca tarayıcıya bir proxy betiği verilir. Diğer bütün trafik normal DNS'ini kullanır." },
  { q: 'Nasıl tamamen kapatırım ya da kaldırırım?', a: "Tepsi simgesine sağ tıklayıp Çıkış'ı seç; bütün kurallar geri alınır. Kaldırmak için .exe dosyasını silmen yeterli. İnternet bozulursa Ayarlar'daki \"DNS'i onar\" düğmesini kullan." },
  { q: 'Web modunda sayfa açılmıyor.', a: 'Tarayıcı açıksa sayfayı yenile. Firefox kullanıyorsan Ayarlar > Ağ Ayarları\'nda "Sistem proxy ayarlarını kullan" seçili olmalı.' },
];
