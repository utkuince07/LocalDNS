// Tanıtım videosunu kaydeder (run.sh çağırır). Sahne: director.html. Ortam:
//   STAGE   director.html'in adresi (http://localhost:4199/director.html)
//   UI_URL  motorun arayüz adresi, anahtarıyla (deneme kipi: bilgisayarın ayarlarına dokunulmaz)
//   SITE    derlenmiş sitenin önizleme adresi (http://localhost:4179/)
//   ANDROID Android arayüzünün adresi (tarayıcı önizlemesindeki sahte köprüyle çalışır)
//   LANG    tr | en,  VERSION  gösterilecek sürüm,  OUT  karelerin yazılacağı klasör
// Kareler Chrome'un ekran yayınından (CDP screencast) 1920x1080 JPEG olarak alınır; zaman damgalarıyla
// birlikte OUT/frames.json'a yazılır, encode.sh bunları sabit 30 kare/sn videoya çevirir.
const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');

const { STAGE, UI_URL, SITE, ANDROID, LANG = 'tr', VERSION = '', OUT } = process.env;
const tr = LANG === 'tr';
const T = (a, b) => (tr ? a : b);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
// Sesli anlatım (isteğe bağlı): NARR=durations.json (tts.py). Her sahne en az kendi cümlesi kadar sürer;
// sahnelerin başladığı anlar OUT/marks.json'a yazılır, encode.py sesleri oraya yerleştirir.
const NARR = process.env.NARR ? JSON.parse(fs.readFileSync(process.env.NARR, 'utf8')) : {};
const LEAD = 0.3; // sahne başladıktan sonra sesin girdiği an (sn)
const marks = {};
const mark = (n) => { marks[n] = Date.now() / 1000; };
const hold = async (n, pad = 700) => {
  if (!NARR[n]) return;
  const left = (marks[n] + LEAD + NARR[n]) * 1000 + pad - Date.now();
  if (left > 0) await sleep(left);
};
const stepMs = (n, ms) => Math.max(ms, NARR[n] ? Math.round((NARR[n] + LEAD) * 1000 + 1800) : 0);
const UA = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36';
const INSTALL_CMD = 'curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh | sh';

const STEPS = 7;

(async () => {
  fs.mkdirSync(OUT, { recursive: true });
  const b = await chromium.launch();
  const ctx = await b.newContext({ viewport: { width: 1280, height: 720 }, deviceScaleFactor: 1.5, userAgent: UA });
  const errs = [];
  await ctx.addInitScript(({ lang, site }) => {
    try {
      localStorage.setItem('ld.onboarded', '1'); localStorage.setItem('ld.lang', lang); localStorage.setItem('ld.theme', location.origin === site ? 'light' : 'dark'); // site açık, uygulama koyu temada
    } catch { /* */ }
  }, { lang: LANG, site: new URL(SITE).origin });

  // Motor: arayüz başka bir sayfanın içinde açılmayı reddeder (güvenlik); yalnızca bu kayıt için o başlık kaldırılır.
  // Durum, görüntüde bu makinenin koşullarını (Linux, CI ağı) göstermesin diye sabitlenir (README görüntüleriyle aynı).
  const engine = new URL(UI_URL).origin;
  await ctx.route(`${engine}/**`, async (r) => {
    const u = r.request().url();
    const res = await r.fetch();
    const headers = { ...res.headers() };
    delete headers['content-security-policy']; delete headers['x-frame-options'];
    if (/\/api\/stats/.test(u)) {
      const j = await res.json();
      if (j.dns) { j.dns.path = { name: 'Cloudflare', tier: 0 }; j.dns.upstreams = [{ name: 'Cloudflare', ms: 21, fails: 0, wins: 12 }, { name: 'Google', ms: 27, fails: 0, wins: 4 }, { name: 'Quad9', ms: 34, fails: 0, wins: 1 }]; }
      delete j.alert;
      if (j.prefs) { j.prefs.lang = LANG; j.prefs.platform = 'windows'; j.prefs.canAutostart = true; }
      return r.fulfill({ response: res, headers, json: j });
    }
    if (/\/api\/update$/.test(u)) {
      return r.fulfill({ json: { current: VERSION, checked: true, available: false, latest: VERSION, canApply: true, releases: [{ version: VERSION, date: '', current: true, notes: [] }] } });
    }
    return r.fulfill({ response: res, headers });
  });
  // Site içindeki indirme bağlantıları dışarı gitmesin
  await ctx.route(/github\.com\/.*\/releases\//, (r) => r.abort());

  const page = await ctx.newPage();
  page.on('pageerror', (e) => errs.push(e.message));
  await page.goto(STAGE);
  await page.evaluate(() => document.fonts.ready);

  // ---- kayıt ----
  const cdp = await ctx.newCDPSession(page);
  const frames = [];
  let clockOff = null;
  let n = 0;
  cdp.on('Page.screencastFrame', async (f) => {
    const file = `f${String(n++).padStart(5, '0')}.jpg`;
    fs.writeFileSync(path.join(OUT, file), Buffer.from(f.data, 'base64'));
    if (clockOff === null) clockOff = Date.now() / 1000 - f.metadata.timestamp;
    frames.push({ file, t: f.metadata.timestamp });
    cdp.send('Page.screencastFrameAck', { sessionId: f.sessionId }).catch(() => {});
  });

  const D = (fn, ...a) => page.evaluate(({ fn, a }) => window.D[fn](...a), { fn, a });
  const box = async (frame, sel) => {
    const bb = await page.frameLocator(frame).locator(sel).first().boundingBox();
    return { x: bb.x + bb.width / 2, y: bb.y + bb.height / 2 };
  };
  const tap = async (frame, sel, ms = 800) => {
    const p = await box(frame, sel);
    await D('move', p.x, p.y, ms); await sleep(120);
    await page.mouse.click(p.x, p.y); await D('ripple');
  };
  const wheel = async (x, y, dy, times, gap = 420) => {
    await D('move', x, y, 600);
    for (let i = 0; i < times; i++) { await page.mouse.move(x, y); await page.mouse.wheel(0, dy); await sleep(gap); }
  };

  // çerçeveleri önceden yükle (görünmezken): sahne geçişinde hazır olsunlar
  await page.evaluate(({ ui, site, and }) => {
    document.getElementById('app').src = ui; document.getElementById('site').src = site; document.getElementById('and').src = and;
  }, { ui: UI_URL, site: `${SITE}?lang=${LANG}`, and: ANDROID });
  await sleep(3500);
  // uygulama kapalı başlasın (önceki bir kayıttan bağlı kalmış olabilir)
  const appFrame = page.frames().find((f) => f.url().startsWith(engine));
  const stop = () => appFrame.evaluate(() => fetch('/api/stop', { method: 'POST', headers: { 'x-localdns': KEY, 'content-type': 'application/json' }, body: '{}' })).catch(() => {}); // eslint-disable-line no-undef
  await stop();
  await appFrame.evaluate((l) => fetch('/api/prefs', { method: 'POST', headers: { 'x-localdns': KEY, 'content-type': 'application/json' }, body: JSON.stringify({ lang: l }) }), LANG).catch(() => {}); // eslint-disable-line no-undef
  await sleep(2500);
  const andFrame = page.frames().find((f) => f.url().startsWith(ANDROID));
  await andFrame.evaluate(({ v, l }) => { LD._s.version = v; LD._s.adOn = true; LD._s.lang = l; }, { v: VERSION, l: LANG }).catch((e) => errs.push('android: ' + e.message));
  await D('setup', Array.from({ length: STEPS }));
  await D('move', 1350, 780, 10);

  await cdp.send('Page.startScreencast', { format: 'jpeg', quality: 92, maxWidth: 1920, maxHeight: 1080, everyNthFrame: 1 });
  await sleep(400);

  // 0) açılış
  await page.evaluate(({ h, p }) => { document.getElementById('ih').textContent = h; document.getElementById('ip').textContent = p; }, {
    h: T("Discord'a ve engelli sitelere VPN'siz bağlan.", 'Open Discord and blocked sites without a VPN.'),
    p: T('Ücretsiz ve açık kaynak · Windows, Android, Linux ve macOS', 'Free and open source · Windows, Android, Linux and macOS'),
  });
  await D('full', 'intro', true); mark('intro'); await sleep(3800); await hold('intro');
  await D('full', 'intro', false); await sleep(500);
  await D('chrome', true);

  // 1) indir
  await D('step', 0, stepMs('download', 8500)); mark('download');
  await D('scene', 'site');
  await D('text', T('1 · İndir', '1 · Download'), T('Siteye gir,<br>indir düğmesine bas', 'Open the site,<br>press download'),
    T('Site cihazını tanır ve sana uygun dosyayı öne çıkarır. Hesap açman gerekmez.', 'The site recognizes your device and puts the right file first. No account needed.'));
  await sleep(1600);
  {
    const p = await box('#site', '.dlset .btn.big');
    await D('move', p.x, p.y, 1100); await page.mouse.move(p.x, p.y); await sleep(700); await D('ripple'); await sleep(900);
  }
  await sleep(1800); await hold('download');

  // 2) kur
  await D('step', 1, stepMs('install', 9000));
  await page.evaluate((items) => window.D.card(items), [
    { title: T('İndir', 'Download'), text: T("LocalDNS-Setup.exe'yi indir.", 'Download LocalDNS-Setup.exe.') },
    { title: T('Aç ve kur', 'Open and install'), text: T('Windows izin isteyince "Evet" de. Başlat menüsüne eklenir.', 'Answer "Yes" when Windows asks. It is added to the Start menu.') },
    { title: T('Bağlan', 'Connect'), text: T('Güç düğmesine bas. Hepsi bu.', 'Press the power button. That is all.') },
  ]);
  await page.evaluate(() => { document.getElementById('fsz').textContent = '13 MB'; });
  await D('scene', 'card'); mark('install');
  await D('text', T('2 · Kur', '2 · Install'), T('Bir dakikada hazır', 'Ready in a minute'),
    T('Kurulum sihirbazı birkaç tıkla biter. İstersen Ayarlar › Uygulamalar\'dan tek tıkla kaldırırsın.', 'The installer is done in a few clicks. Remove it any time from Settings › Apps.'));
  await sleep(900); await D('cardOn', 0); await sleep(2300); await D('cardOn', 1); await sleep(2600); await D('cardOn', 2); await sleep(2600); await hold('install');

  // 3) bağlan
  await D('step', 2, stepMs('connect', 11000));
  await D('scene', 'app'); mark('connect');
  await D('text', T('3 · Bağlan', '3 · Connect'), T('Tek dokunuşla bağlan', 'Connect with one tap'),
    T('Güç düğmesine bas: Discord, sesli sohbet ve engelli siteler birlikte açılır. Araya kimsenin sunucusu girmez.', 'Press the power button: Discord, voice chat and blocked sites open together. No one else\'s server in between.'));
  await sleep(1800);
  await tap('#app', '#go', 1000);
  await sleep(6800);
  await D('move', 1240, 650, 900); await sleep(1200); await hold('connect');

  // 4) ana sayfa ayrıntıları
  await D('step', 3, stepMs('home', 8500)); mark('home');
  await D('text', T('Ana sayfa', 'Home'), T('Neyin açık olduğunu<br>görürsün', 'See what is open'), '', [
    T('Discord: yazı, sesli ve görüntülü sohbet', 'Discord: text, voice and video chat'),
    T('Engelli siteler kendiliğinden algılanır ve açılır', 'Blocked sites are detected and opened automatically'),
    T('Adresler sağlayıcına değil, şifreli sorulur', 'Addresses are looked up encrypted, not by your provider'),
  ]);
  await wheel(950, 420, 220, 4, 700);
  await sleep(1500);
  await wheel(950, 420, -400, 2, 500);
  await sleep(1200); await hold('home');

  // 5) ayarlar
  await D('step', 4, stepMs('settings', 12500)); mark('settings');
  await D('text', T('Ayarlar', 'Settings'), T('İstediğin gibi ayarla', 'Make it yours'), '', [
    T('Reklam ve zararlı site engelleyici', 'Ad and malicious site blocker'),
    T('Koyu ya da açık tema, renk paleti', 'Dark or light theme, color palette'),
    T('Bilgisayar açılınca kendiliğinden başlasın', 'Start automatically with your computer'),
  ]);
  await tap('#app', '#nset', 900); await sleep(1300);
  await D('move', 1180, 560, 700);
  // ayar kartlarına sırayla, yumuşakça kaydır ve her birinde dur
  for (const names of [['#adc'], ['Başlangıç ve uyarılar', 'Startup and alerts'], ['Görünüm', 'Appearance']]) {
    await appFrame.evaluate((names) => {
      const el = names[0].startsWith('#') ? document.querySelector(names[0])
        : [...document.querySelectorAll('h3')].find((h) => names.some((x) => h.textContent.trim().endsWith(x)))?.closest('.card');
      el?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }, names);
    await sleep(Math.max(2900, NARR.settings ? (NARR.settings * 1000 - 1500) / 3 : 0));
  }
  await hold('settings');

  // 7) android
  await D('step', 5, stepMs('android', 10000));
  await D('scene', 'phone'); mark('android');
  await D('text', 'Android', T('Telefonda da aynı', 'Same on your phone'),
    T('Düğmeye dokun, Android\'in sorduğu bağlantı iznine bir kez "Tamam" de. Verilerin başka birinin sunucusuna gitmez.', 'Tap the button and accept Android\'s connection prompt once. Your data never goes to anyone else\'s server.'));
  await sleep(1800);
  await tap('#and', '#go', 1000);
  await sleep(5200);
  await D('move', 1240, 650, 900); await sleep(1200); await hold('android');

  // 8) linux ve macos
  await D('step', 6, stepMs('linux', 10000));
  await page.evaluate(({ t, chips }) => {
    document.getElementById('ttl').textContent = t;
    document.getElementById('oschips').innerHTML = chips.map((c) => `<span>${c}</span>`).join('');
  }, { t: T('Terminal', 'Terminal'), chips: [T('Linux · tek dosya', 'Linux · one file'), T('macOS · tek dosya', 'macOS · one file'), 'macOS · Homebrew'] });
  await D('scene', 'term'); mark('linux');
  await D('text', 'Linux · macOS', T('Tek komutla kur', 'Install with one command'),
    T('Komut son sürümü indirir, sağlam olduğunu kontrol eder ve kurar. Uygulama tarayıcıda açılır.', 'The command downloads the latest version, checks it and installs it. The app opens in your browser.'));
  await sleep(800);
  await page.evaluate((lines) => window.D.type(lines, 60), [
    { cmd: INSTALL_CMD },
    { out: true, html: `<span class="c"># ${T('kurulduktan sonra', 'after installing')}</span>`, wait: 300 },
    { cmd: 'sudo localdns' },
  ]);
  await sleep(2600); await hold('linux');

  // 9) kapanış
  await D('move', 1400, 820, 500);
  await D('chrome', false); await D('scene', 'none');
  await page.evaluate(({ h, b }) => {
    document.getElementById('oh').textContent = h;
    document.getElementById('ob').innerHTML = b.map((x) => `<span>${x}</span>`).join('');
  }, {
    h: T("Discord'a ve engelli sitelere VPN'siz bağlan.", 'Open Discord and blocked sites without a VPN.'),
    b: [T('Ücretsiz', 'Free'), T('Açık kaynak', 'Open source'), T('Veri toplamaz', 'No data collected'), T('Hesap yok', 'No account')],
  });
  await sleep(500);
  await D('full', 'outro', true); mark('outro'); await sleep(4500); await hold('outro', 1200);

  await cdp.send('Page.stopScreencast');
  await sleep(300);
  // uygulamada bağlantıyı kapat (deneme kipi; temiz bırak)
  await stop();
  fs.writeFileSync(path.join(OUT, 'frames.json'), JSON.stringify(frames));
  // anlatımın başlangıçları, karelerle aynı saatte (sn)
  fs.writeFileSync(path.join(OUT, 'marks.json'), JSON.stringify(Object.fromEntries(Object.entries(marks).map(([k, v]) => [k, v - (clockOff || 0) + LEAD]))));
  await b.close();
  console.log(`${frames.length} kare`, errs.length ? errs : '');
})().catch((e) => { console.error(e); process.exit(1); });
