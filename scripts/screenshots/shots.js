// README ekran görüntülerini üretir (run.sh çağırır). Ortam:
//   UI_URL   motorun arayüz adresi, anahtarıyla (http://127.0.0.1:18053/#k=...)
//   SITE_URL derlenmiş sitenin önizleme adresi (http://localhost:4179/)
//   ANDROID  android/assets/app.html yolu (tarayıcı önizlemesindeki sahte köprüyle çalışır)
//   VERSION  gösterilecek sürüm (2.0.39)
//   WORK     ara dosyaların klasörü
// Çıktılar WORK içine yazılır; birleştirme ve GIF run.sh / compose.py'de.
const { chromium } = require('playwright');
const path = require('path');
const { UI_URL, SITE_URL, ANDROID, VERSION = '', WORK } = process.env;
const W = (f) => path.join(WORK, f);

// Motordan gelen durum, görüntüde makinenin kendi koşullarını (CI ağı, Linux) göstermesin diye sabitlenir:
// DNS yolu ve hız normal, uyarı yok, platform Windows, dil istenen dil.
const EN_MSG = 'If your browser is open, close it completely and reopen it. The browser\'s "secure DNS / DNS-over-HTTPS" and browser VPN must be off.';
async function steady(page, lang) {
  await page.route(/\/api\/stats/, async (r) => {
    const res = await r.fetch(); const j = await res.json();
    if (j.dns) { j.dns.path = { name: 'Cloudflare', tier: 0 }; j.dns.upstreams = [{ name: 'Cloudflare', ms: 21, fails: 0, wins: 12 }]; }
    delete j.alert;
    if (j.prefs) { j.prefs.lang = lang; j.prefs.platform = 'windows'; j.prefs.canAutostart = true; }
    if (lang === 'en' && j.msg && j.msg.startsWith('Tarayıcın açıksa')) j.msg = EN_MSG;
    r.fulfill({ response: res, json: j });
  });  // Güncelleme ışığı: deneme kipinde ve CI'da GitHub'a sorulmaz, "en son sürüm" (yeşil) gösterilir
  await page.route(/\/api\/update$/, (r) => r.fulfill({ json: { current: VERSION, checked: true, available: false, latest: VERSION, canApply: true,
    releases: [{ version: VERSION, date: '', current: true, notes: [] }] } }));
}

(async () => {
  const b = await chromium.launch();
  const errs = [];
  const watch = (p) => p.on('pageerror', (e) => errs.push(e.message));

  // --- Android: bağlı ana sayfa + Loglar (uygulamanın tarayıcı önizlemesi) ---
  {
    const p = await b.newPage({ viewport: { width: 450, height: 900 } }); watch(p);
    await p.addInitScript(() => { localStorage.setItem('ld.onboarded', '1'); localStorage.setItem('ld.lang', 'tr'); });
    await p.goto('file://' + ANDROID); await p.waitForTimeout(800);
    await p.evaluate((v) => { LD._s.version = v; LD._s.adOn = true; LD._s.lang = 'tr'; }, VERSION);
    await p.click('#go'); await p.waitForTimeout(1500);
    await p.evaluate(() => { LD._s.since = Date.now() - 756000; }); await p.waitForTimeout(1300);
    await p.screenshot({ path: W('and-home.png') });
    await p.click('[data-t=log]'); await p.waitForTimeout(900);
    await p.screenshot({ path: W('and-log.png') });
    await p.close();
  }

  // --- Windows arayüzü, İngilizce: bağlı ana sayfa + Ayarlar (reklam engelleyici kartından) ---
  {
    const p = await b.newPage({ viewport: { width: 400, height: 760 }, deviceScaleFactor: 2 }); watch(p);
    await p.addInitScript(() => localStorage.setItem('ld.onboarded', '1'));
    await steady(p, 'en');
    await p.goto(UI_URL); await p.waitForTimeout(1800);
    await p.click('#go'); await p.waitForTimeout(6000);
    await p.screenshot({ path: W('en-on.png') });
    await p.click('#nset'); await p.waitForTimeout(900);
    await p.evaluate(() => {
      const e = document.getElementById('adc'); e.scrollIntoView({ block: 'start' });
      document.querySelectorAll('*').forEach((x) => {
        if (x.scrollHeight > x.clientHeight + 20 && getComputedStyle(x).overflowY !== 'visible' && x.contains(e)) x.scrollTop += e.getBoundingClientRect().top - x.getBoundingClientRect().top - 12;
      });
    });
    await p.waitForTimeout(500);
    await p.screenshot({ path: W('en-set.png') });
    await p.click('#nhome').catch(() => {}); await p.waitForTimeout(300);
    await p.click('#go'); await p.waitForTimeout(3000);
    await p.close();
  }

  // --- Windows arayüzü, Türkçe: tanıtım videosu (bağlan → Ayarlar → geri → kes) ---
  {
    const ctx = await b.newContext({ viewport: { width: 380, height: 720 }, recordVideo: { dir: W('vid'), size: { width: 380, height: 720 } } });
    await ctx.addInitScript(() => localStorage.setItem('ld.onboarded', '1'));
    const q = await ctx.newPage(); watch(q); await steady(q, 'tr');
    await q.goto(UI_URL); await q.waitForTimeout(2200);
    await q.click('#go'); await q.waitForTimeout(4500);
    await q.click('#nset'); await q.waitForTimeout(1200);
    for (let i = 0; i < 6; i++) { await q.mouse.wheel(0, 260); await q.waitForTimeout(450); }
    await q.waitForTimeout(800); await q.click('#nhome').catch(() => {}); await q.waitForTimeout(1200);
    await q.click('#go'); await q.waitForTimeout(2500);
    await ctx.close();
  }

  // --- Site: masaüstü açılış bölümü (uygulama penceresiyle) + telefon ana ekranı, iki dilde ---
  for (const l of ['tr', 'en']) {
    const d = await b.newPage({ viewport: { width: 1440, height: 900 }, userAgent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36' }); watch(d);
    await d.addInitScript((l) => { localStorage.setItem('ld.lang', l); localStorage.setItem('ld.theme', 'light'); }, l);
    await d.goto(SITE_URL, { waitUntil: 'networkidle' }); await d.mouse.move(300, 200); await d.waitForTimeout(1500);
    await d.evaluate(() => window.scrollTo({ top: 0, behavior: 'instant' }));
    await d.waitForTimeout(2000); // uygulama demosunun güç düğmesi belirsin
    // üst çubukta bir simgenin üzerine gelinir: ad etiketi görünsün
    await d.locator('.links .nl').nth(1).hover(); await d.waitForTimeout(700);
    await d.screenshot({ path: W(`site-d-${l}.png`) });
    await d.close();
    // README kapağı: sitenin giriş bölümü, düğmesiz ve bağlı uygulama penceresiyle
    const k = await b.newPage({ viewport: { width: 1280, height: 560 }, deviceScaleFactor: 1.5 }); watch(k);
    await k.addInitScript((l) => { localStorage.setItem('ld.lang', l); localStorage.setItem('ld.theme', 'light'); }, l);
    await k.goto(SITE_URL, { waitUntil: 'networkidle' });
    await k.addStyleTag({ content: '.nav .links,.nav .themeb,.nav .btn,.nav .tbtn,.dlset,.trust,.hstage figcaption,.totop,.spot,.ssnote,.hsteps,.hero::after{display:none!important}.nav{position:absolute!important;left:48px;right:auto}.hero{margin-top:0!important;padding-top:44px!important;padding-bottom:300px!important;--cut:0px!important}.hstage{height:620px}.hmain{align-self:start;padding-top:92px}.hero h1{font-size:68px!important}' });
    await k.click('.hstage .pb'); await k.waitForTimeout(4000);
    await k.evaluate(() => window.scrollTo({ top: 0, behavior: 'instant' })); await k.waitForTimeout(700);
    await k.screenshot({ path: W(`banner-${l}.png`) });
    await k.close();
    const m = await b.newPage({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true, userAgent: 'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Mobile Safari/537.36' }); watch(m);
    await m.addInitScript((l) => { localStorage.setItem('ld.lang', l); localStorage.setItem('ld.theme', 'light'); }, l);
    await m.goto(SITE_URL, { waitUntil: 'networkidle' }); await m.waitForTimeout(1500);
    await m.screenshot({ path: W(`site-m-${l}.png`) });
    await m.close();
  }

  await b.close();
  if (errs.length) { console.error('Sayfa hataları:', errs); process.exit(1); }
})().catch((e) => { console.error(e); process.exit(1); });
