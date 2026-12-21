import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import { useLiquidIndicator } from '../liquidTab.js';
import { APP, SITETEST } from '../data.js';
import { formatUptime, DNS_LIST, AD_LEVELS } from '../useAppDemo.js';
import { locale, t } from '../i18n.js';

const BIG = { 'kapalı': t("Kapalı", "Off"), 'başlıyor': t("Bağlanıyor…", "Connecting…"), 'açık': t("Bağlı", "Connected"), 'duruyor': t("Kesiliyor…", "Disconnecting…") };
const SUB = t("Discord ve engelli siteler açılıyor. Engelli siteler kendiliğinden algılanıp tünelden geçiyor.", "Discord and blocked sites are open. Blocked sites are detected automatically and go through the tunnel.");
const REACH = [
  ['head', 'Discord', t("Yazı, sesli ve görüntülü sohbet", "Text, voice and video chat")],
  ['globe', t("Engelli siteler", "Blocked sites"), t("Kendiliğinden algılanır, tünelden açılır", "Detected automatically, opened through the tunnel")],
  ['shield', t("Güvenli DNS", "Secure DNS"), t("Adresler sağlayıcının DNS'i yerine şifreli çözülür", "Addresses resolve encrypted instead of via your provider's DNS")],
];
const TABS = [['home', t("Ana sayfa", "Home")], ['set', t("Ayarlar", "Settings")], ['stat', t("İstatistik", "Stats")], ['log', t("Loglar", "Logs")]];
// Uygulamadaki sekme simgeleriyle aynı
const TAB_ICONS = {
  home: <><path d="M3.5 10.5 12 3.5l8.5 7" /><path d="M5.5 9v11h4.5v-6h4v6h4.5V9" /></>,
  set: <><path d="M4 7h9M17 7h3M4 17h3M11 17h9" /><circle cx="15" cy="7" r="2.2" /><circle cx="9" cy="17" r="2.2" /></>,
  stat: <><path d="M3.5 20.5h17" /><rect x="5" y="11" width="3.4" height="6.5" rx="1" /><rect x="10.3" y="5" width="3.4" height="12.5" rx="1" /><rect x="15.6" y="8.5" width="3.4" height="9" rx="1" /></>,
  log: <><rect x="4.5" y="3.5" width="15" height="17" rx="2.5" /><path d="M8.5 8.5h7M8.5 12h7M8.5 15.5h4" /></>,
};
// İstatistik sekmesi için örnek sayılar (son 7 gün; bugün canlı sayaçla artar)
const WEEK = [[t("Cum", "Fri"), 418], [t("Cmt", "Sat"), 515], [t("Paz", "Sun"), 602], [t("Pzt", "Mon"), 377], [t("Sal", "Tue"), 461], [t("Çar", "Wed"), 388]];
const TODAY = t("Bugün", "Today");
const TOP = [['doubleclick.net', 812], ['googlesyndication.com', 604], ['app-measurement.com', 377], ['adservice.google.com', 215]];
const SPEED = [['Cloudflare', 18], ['Quad9', 27], ['Google', 31], ['AdGuard', 44]];
// Kart başlığı simgeleri (uygulamadakiyle aynı çizgi stili)
const HI = {
  upd: <><path d="M12 4v11M7 10l5 5 5-5" /><path d="M5 20h14" /></>,
  start: <><path d="M12 3v8" /><path d="M6.5 7a7 7 0 1 0 11 0" /></>,
  dns: <><rect x="4" y="4" width="16" height="7" rx="2" /><rect x="4" y="13" width="16" height="7" rx="2" /><path d="M8 7.5h.01M8 16.5h.01" /></>,
  ad: <><circle cx="12" cy="12" r="8" /><path d="m6.5 6.5 11 11" /></>,
  thr: <><path d="M12 3 5 6v5c0 4.5 3 8 7 10 4-2 7-5.5 7-10V6z" /><path d="m9.5 12 2 2 3.5-4" /></>,
  look: <><circle cx="12" cy="12" r="8" /><path d="M12 4a8 8 0 0 0 0 16z" fill="currentColor" /></>,
  file: <><path d="M6 3h8l4 4v14H6z" /><path d="M14 3v4h4" /></>,
  test: <><circle cx="11" cy="11" r="6.5" /><path d="m16 16 4 4" /></>,
  fix: <><path d="M14.5 6.5a4 4 0 0 0-5 5L4 17l3 3 5.5-5.5a4 4 0 0 0 5-5l-2.5 2.5-2.5-.5-.5-2.5z" /></>,
};
const ACCENTS = [['#4d94ff', t("Mavi", "Blue")], ['#2dd4bf', t("Turkuaz", "Teal")], ['#a78bfa', t("Mor", "Purple")], ['#f472b6', t("Pembe", "Pink")], ['#fb923c', t("Turuncu", "Orange")]];
const KIND = (t) => (t.startsWith('[OK]') ? 'ok' : t.startsWith('[!]') || t.startsWith('[UYARI]') ? 'wn' : t.startsWith('[HATA]') ? 'er' : 'in');
const VERDICT = t("Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: acil veri (ilk bayt), acil veri (ad içinde).", "The site is blocked by its name (SNI). LocalDNS can open it with: urgent data (first byte), urgent data (inside name).");

export default function AppDemo({ demo }) {
  const { state, tab, uptime, queries, voice, logs, ad, adLevel, adCount, dns, upd, tunnels, blocked } = demo;
  const on = state === 'açık';
  const busy = state === 'başlıyor' || state === 'duruyor';
  const cls = on ? 'on' : busy ? 'busy' : '';
  const [site, setSite] = useState(() => t('ornek-site.com', 'example-site.com'));
  const [test, setTest] = useState(null); // null | 'run' | 'done'
  const [flash, setFlash] = useState(false);
  const setRef = useRef(null);
  // Yeni ayarlar: açılışta başlatma ve bağlanma varsayılan olarak kapalı
  const [autoStart, setAutoStart] = useState(false);
  const [autoConn, setAutoConn] = useState(false);
  const [notify, setNotify] = useState(true);
  const [hotkey, setHotkey] = useState(false);
  const [dnsAuto, setDnsAuto] = useState(false);
  const [speed, setSpeed] = useState(null); // null | 'run' | 'done'
  const [threat, setThreat] = useState(false);
  const [theme, setTheme] = useState('dark');
  const [accent, setAccent] = useState(ACCENTS[0][0]);
  const [q, setQ] = useState('');
  const [chip, setChip] = useState('all');
  const [toastMsg, setToastMsg] = useState('');
  const toastTimerRef = useRef(0);
  const toast = (m) => { setToastMsg(m); clearTimeout(toastTimerRef.current); toastTimerRef.current = setTimeout(() => setToastMsg(''), 2600); };
  useEffect(() => () => clearTimeout(toastTimerRef.current), []);
  // Kayan seçim: tek seçimli gruplarda seçili düğmenin vurgusu, sekmelerdeki gibi kayarak gider
  const rootRef = useRef(null);
  const tabsBoxRef = useRef(null);
  const tabsIndRef = useRef(null);
  useLiquidIndicator(tabsBoxRef, tabsIndRef, 'button.on', tab, { axisX: true });
  useLayoutEffect(() => {
    rootRef.current?.querySelectorAll('.dgl').forEach((i) => {
      const b = i.parentNode.querySelector(':scope>button[aria-checked=true],:scope>button[aria-pressed=true]');
      if (!b) { i.style.opacity = 0; return; }
      const first = !i.style.width;
      if (first) i.style.transition = 'none';
      Object.assign(i.style, { opacity: 1, width: `${b.offsetWidth}px`, height: `${b.offsetHeight}px`, transform: `translate(${b.offsetLeft}px,${b.offsetTop}px)` });
      if (first) { void i.offsetWidth; i.style.transition = ''; }
    });
  });

  // Ayarlarda arama: kart başlığı ya da metninde geçiyorsa gösterilir
  const SEARCH = {
    upd: 'güncelleme sürüm update version', start: 'başlangıç uyarılar windows açılınca bağlan kısayol startup alerts boot connect hotkey', dns: 'dns sunucusu cloudflare google quad9 adguard hız otomatik server speed auto',
    ad: 'reklam engelleyici liste ad blocker list', thr: 'zararlı site koruması oltalama virüs malicious phishing virus', look: 'görünüm tema vurgu rengi renk paleti özel renk görev çubuğu simgesi koyu açık dil appearance theme accent color palette custom color taskbar icon dark light language',
    file: 'ayarlar dosyası dışa içe aktar settings file export import', test: 'site testi engel site test block', fix: 'onarım dns proxy repair',
  };
  const ql = q.trim().toLocaleLowerCase(locale);
  const show = (id) => !ql || SEARCH[id].includes(ql);
  const head = (id, title, extra) => (
    <div className="scr"><span className="hd"><span className="hi"><svg viewBox="0 0 24 24" aria-hidden="true">{HI[id]}</svg></span><b>{title}</b></span>{extra}</div>
  );
  const grp = (label, ids) => ids.some(show) && <div className="grp">{label}</div>;
  const entries = logs.map(({ id, line }) => { const [t, ...r] = line.split('  '); const text = r.join('  '); return { id, t, text: text.replace(/^\[(OK|i|!|UYARI|HATA)\]\s*/, ''), k: KIND(text) }; });
  const counts = entries.reduce((c, e) => ({ ...c, [e.k]: (c[e.k] || 0) + 1 }), {});

  const sw = (label, value, set, logOn, logOff) => (
    <button className={`dsw ${value ? 'on' : ''}`} role="switch" aria-checked={value} aria-label={label}
      onClick={() => { set(!value); demo.log(!value ? logOn : logOff); }} />
  );

  const measure = () => {
    setSpeed('run');
    setTimeout(() => { setSpeed('done'); demo.log(t('[OK] DNS hızı', '[OK] DNS speed') + ': Cloudflare 18 ms · Quad9 27 ms · Google 31 ms · AdGuard 44 ms'); }, 1200);
  };

  // güncelleme ışığı: Ayarlar'ı açar, Güncelleme kartını gösterir
  const openUpdate = () => {
    demo.setTab('set');
    setFlash(true);
    setTimeout(() => setFlash(false), 1200);
    requestAnimationFrame(() => setRef.current?.scrollTo({ top: 0, behavior: 'smooth' }));
  };

  const runTest = (e) => {
    e.preventDefault();
    if (!site.trim() || test === 'run') return;
    setTest('run');
    setTimeout(() => {
      setTest('done');
      demo.log(t(`[i] Site testi ${site.trim()}: adına (SNI) bakılarak engelleniyor; acil veri yöntemleri açıyor.`, `[i] Site test ${site.trim()}: blocked by name (SNI); urgent data methods open it.`));
    }, 1400);
  };

  return (
    <div className={`app ${theme === 'light' ? 'light' : ''} ${on ? 'st-on' : busy ? 'st-busy' : ''}`} style={{ '--a-ac': accent, '--a-ach': accent }} role="group" aria-label={t('LocalDNS canlı demo penceresi', 'LocalDNS live demo window')} ref={rootRef}>
      <div className="tb" aria-hidden="true"><i /><span>LocalDNS</span><b>–</b><b>□</b><b>✕</b></div>
      <div className="ab">
        <div className="ah">
          <span className="logo sm"><Icon name="node" size={15} strokeWidth={2.2} /></span>LocalDNS
          <button className="upl" onClick={openUpdate} title={t('En son sürümü kullanıyorsun (yeşil). Yeni sürüm gelince turuncu yanar.', "You're up to date (green). It turns orange when a new version is out.")} aria-label={t('Güncelleme durumu: en son sürüm', 'Update status: latest version')}><i /></button>
          <em><Icon name="power" size={16} /></em>
        </div>
        <div className="tabs" role="tablist" aria-label={t('Demo sekmeleri', 'Demo tabs')} ref={tabsBoxRef}>
          <i className="ind" aria-hidden="true" ref={tabsIndRef} />
          {TABS.map(([id, label]) => (
            <button key={id} role="tab" aria-selected={tab === id} className={tab === id ? 'on' : ''} onClick={() => demo.setTab(id)}>
              <svg viewBox="0 0 24 24" aria-hidden="true">{TAB_ICONS[id]}</svg>{label}
            </button>
          ))}
        </div>

        {tab === 'home' && (
          <div className="pane">
            <div className="pc">
              <div className={`pg ${on ? 'on' : ''}`}>
                <button className={`pb ${cls}`} onClick={demo.toggle} disabled={busy}
                  aria-label={on ? t('Bağlantıyı kes', 'Disconnect') : t('Bağlan', 'Connect')}>
                  <Icon name="power" size={34} strokeWidth={2.2} />
                </button>
              </div>
              <strong className={cls} aria-live="polite">{BIG[state]}</strong>
              {on && <small>{SUB}</small>}
              <u>{on ? t('Kesmek için dokun', 'Tap to disconnect') : busy ? t('Bekleyin…', 'Please wait…') : t('Bağlanmak için dokun', 'Tap to connect')}</u>
              <ul className={`rch ${on ? 'on' : ''}`}>
                {REACH.map(([ic, t, d]) => (
                  <li key={t}><span><Icon name={ic} size={17} /></span><div><b>{t}</b><small>{d}</small></div></li>
                ))}
              </ul>
            </div>
            {on && <div className="lb">{t('Durum', 'Status')}</div>}
            {on ? (
              <div className="ti">
                <>
                  <div className="w"><span>{t('Engelli siteler', 'Blocked sites')}</span><b><i>{tunnels ? t(`${Math.min(tunnels, 3)} engelli site tünelden açılıyor`, `${Math.min(tunnels, 3)} blocked sites open through the tunnel`) : t('Henüz engelli site açılmadı', 'No blocked site opened yet')}</i></b></div>
                  <div className="w"><span>{t('Tarayıcı', 'Browser')}</span><b><i>{t("Proxy'yi kullanıyor", 'Using the proxy')}</i> <small>· {queries} {t('bağlantı', 'connections')}</small></b></div>
                </>
                <div className="w"><span>{t('Ses sunucusu', 'Voice server')}</span><b>{voice ? <><i>{t('Doğrudan', 'Direct')}</i> <small>· 38 ms · {t('güvenli DNS', 'secure DNS')}</small></> : <small>{t('Bir ses kanalına gir', 'Join a voice channel')}</small>}</b></div>
                <div><span>{t('Çalışma süresi', 'Uptime')}</span><b>{formatUptime(uptime)}</b></div>
                <div><span>{t('DNS sorgusu', 'DNS queries')}</span><b>{queries}</b></div>
              </div>
            ) : <div className="tip0">{t('Bağlanınca durum bilgileri burada görünür.', 'Status details appear here once connected.')}</div>}
          </div>
        )}

        {tab === 'set' && (
          <div className="pane sp" ref={setRef}>
            <label className="srch"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true"><circle cx="11" cy="11" r="6.5" /><path d="m16 16 4 4" /></svg><input value={q} onChange={(e) => setQ(e.target.value)} placeholder={t('Ayarlarda ara', 'Search settings')} aria-label={t('Ayarlarda ara', 'Search settings')} spellCheck={false} /></label>

            {grp(t('Bağlantı', 'Connection'), ['dns', 'start'])}
            {show('dns') && <div className="sc">
              {head('dns', t('DNS sunucusu', 'DNS server'))}
              <p>{t('Sorgular şifreli (DoH) olarak seçtiğin sunuculara aynı anda sorulur, en hızlı cevap kullanılır.', 'Queries go encrypted (DoH) to your chosen servers at once; the fastest answer wins.')}</p>
              <div className="srow"><span>{t('Otomatik seç', 'Auto select')}<small>{t('Her bağlanışta en hızlı iki sunucu.', 'The two fastest servers on each connect.')}</small></span>{sw(t('DNS sunucusunu otomatik seç', 'Auto select DNS server'), dnsAuto, setDnsAuto, t('[OK] DNS sunucusu her bağlanışta otomatik seçilecek.', '[OK] DNS server will be picked automatically on each connect.'), t('[i] DNS otomatik seçimi kapatıldı.', '[i] DNS auto select off.'))}</div>
              <div className="sg four" role="group" aria-label={t('DNS sunucuları', 'DNS servers')} style={dnsAuto ? { opacity: 0.45 } : undefined}>
                {DNS_LIST.map(([id, name]) => (
                  <button key={id} aria-pressed={dns.includes(id)} className={dns.includes(id) ? 'on' : ''} onClick={() => { setDnsAuto(false); demo.toggleDns(id); }}>{name}</button>
                ))}
              </div>
              <button className="dbtn" onClick={measure} disabled={speed === 'run'}>{speed === 'run' ? t('Ölçülüyor…', 'Measuring…') : t('Hızı ölç', 'Measure speed')}</button>
              {speed === 'done' && <div className="spd">
                {SPEED.map(([n, ms]) => <div key={n}><span>{n}</span><i style={{ width: `${Math.round(ms / 44 * 100)}%` }} /><span>{ms} ms</span></div>)}
              </div>}
            </div>}

            {show('start') && <div className="sc">
              {head('start', t('Başlangıç ve uyarılar', 'Startup and alerts'))}
              <div className="srow"><span>{t('Windows açılınca başlat', 'Start with Windows')}<small>{t("Kapalıyken LocalDNS'i sen açarsın.", 'When off, you open LocalDNS yourself.')}</small></span>{sw(t('Windows açılınca başlat', 'Start with Windows'), autoStart, setAutoStart, t('[OK] Windows açılınca tepside başlayacak.', '[OK] Will start in the tray with Windows.'), t('[i] Açılışta başlatma kapatıldı.', '[i] Start at boot off.'))}</div>
              <div className="srow"><span>{t('Açılınca bağlan', 'Connect on open')}<small>{t('Açılınca kendiliğinden bağlanır.', 'Connects automatically when opened.')}</small></span>{sw(t('Açılınca bağlan', 'Connect on open'), autoConn, setAutoConn, t('[OK] Açılınca bağlanacak.', '[OK] Will connect when opened.'), t('[i] Açılınca bağlanma kapatıldı.', '[i] Connect on open off.'))}</div>
              <div className="srow"><span>{t('Kısayol tuşu: Ctrl+Alt+D', 'Hotkey: Ctrl+Alt+D')}<small>{t('Pencereyi açmadan bağlan ya da kes.', 'Connect or disconnect without opening the window.')}</small></span>{sw(t('Kısayol tuşu', 'Hotkey'), hotkey, setHotkey, t('[OK] Kısayol tuşu açık: Ctrl+Alt+D bağlar ya da keser.', '[OK] Hotkey on: Ctrl+Alt+D connects or disconnects.'), t('[i] Kısayol tuşu kapatıldı.', '[i] Hotkey off.'))}</div>
              <div className="srow"><span>{t('Bağlantı uyarıları', 'Connection alerts')}<small>{t('Bağlantı koparsa ve geri gelirse bildirim.', 'Notify when the connection drops and returns.')}</small></span>{sw(t('Bağlantı uyarıları', 'Connection alerts'), notify, setNotify, t('[OK] Bağlantı uyarıları açık.', '[OK] Connection alerts on.'), t('[i] Bağlantı uyarıları kapatıldı.', '[i] Connection alerts off.'))}</div>
            </div>}

            {grp(t('Koruma', 'Protection'), ['ad', 'thr', 'test'])}
            {show('ad') && <div className="sc">
              {head('ad', t('Reklam engelleyici', 'Ad blocker'), <button className={`dsw ${ad ? 'on' : ''}`} role="switch" aria-checked={ad} aria-label={t('Reklam engelleyici', 'Ad blocker')} onClick={() => demo.setAd(!ad)} />)}
              <p>{t("Bağlıyken reklam ve izleme adreslerini DNS'te keser; tarayıcıda ve uygulamalarda çalışır.", 'While connected, blocks ad and tracking addresses in DNS; works in browsers and apps.')}</p>
              <div className="sg two gld" role="radiogroup" aria-label={t('Engel listesi', 'Block list')}><i className="dgl" aria-hidden="true" />
                {Object.entries(AD_LEVELS).map(([id, [name]]) => (
                  <button key={id} role="radio" aria-checked={adLevel === id} className={adLevel === id ? 'on' : ''} onClick={() => demo.setAdLevel(id)}>{name}</button>
                ))}
              </div>
              <p>{ad ? <><span className="okc">{t('Açık', 'On')}</span> · {AD_LEVELS[adLevel][1]} {t('adres', 'addresses')}{on ? t(` · ${adCount} reklam engellendi`, ` · ${adCount} ads blocked`) : ''}</> : t('Kapalı.', 'Off.')}</p>
            </div>}

            {show('thr') && <div className="sc">
              {head('thr', t('Zararlı site koruması', 'Malicious-site protection'), sw(t('Zararlı site koruması', 'Malicious-site protection'), threat, setThreat, t('[OK] Zararlı site koruması açıldı (262.879 adres).', '[OK] Malicious-site protection on (262,879 addresses).'), t('[i] Zararlı site koruması kapatıldı.', '[i] Malicious-site protection off.')))}
              <p>{t('Dolandırıcılık, oltalama (sahte banka / giriş sayfası) ve virüs dağıtan sitelere bağlanmadan keser.', 'Blocks scam, phishing (fake bank / login pages) and malware sites before you connect.')}</p>
              <p>{threat ? <><span className="okc">{t('Açık', 'On')}</span> · {t('262.879 adres', '262,879 addresses')}</> : t('Kapalı.', 'Off.')}</p>
            </div>}

            {show('test') && <div className="sc">
              {head('test', t('Site testi', 'Site test'))}
              <p>{t('Açılmayan bir siteyi yaz: engelin türü bulunur.', "Type a site that won't open to find out how it's blocked.")}</p>
              <form className="dfm" onSubmit={runTest}>
                <input value={site} onChange={(e) => { setSite(e.target.value); setTest(null); }} aria-label={t('Site adresi', 'Site address')} spellCheck={false} />
                <button className="dbtn pri" disabled={test === 'run'}>{test === 'run' ? t('Test ediliyor…', 'Testing…') : t('Test et', 'Test')}</button>
              </form>
              {test === 'done' && <div className="dres">
                <p className="okc">{VERDICT}</p>
                {SITETEST.map(([k, v, c]) => <div className="drow" key={k}><span>{k}</span><b className={c}>{v}</b></div>)}
              </div>}
            </div>}

            {grp(t('Uygulama', 'App'), ['upd', 'look', 'file', 'fix'])}
            {show('upd') && <div className={`sc ${flash ? 'fl' : ''}`}>
              {head('upd', t('Güncelleme', 'Update'), <small className="dim">{APP.version ? `v${APP.version}` : ''}</small>)}
              <p>{upd === 'latest' ? <><span className="okc">{t('En son sürümü kullanıyorsun.', "You're up to date.")}</span> {t('Yeni sürüm gelince sağ üstteki ışık turuncu yanar; "Bu sürümü kur" onu indirir, doğrular ve kurar.', 'When a new version is out the light in the top right turns orange; "Install this version" downloads, verifies and installs it.')}</> : t('Kendiliğinden bir şey indirilmez. Denetle; yeni sürüm varsa burada görünür.', 'Nothing downloads by itself. Check, and any new version shows up here.')}</p>
              <button className="dbtn" onClick={demo.checkUpdate} disabled={upd === 'checking'}>{upd === 'checking' ? t('Denetleniyor…', 'Checking…') : t('Güncellemeleri denetle', 'Check for updates')}</button>
            </div>}

            {show('look') && <div className="sc">
              {head('look', t('Görünüm', 'Appearance'))}
              <div className="srow"><span>{t('Tema', 'Theme')}</span>
                <div className="sg two gld" role="radiogroup" aria-label={t('Tema', 'Theme')} style={{ width: 150 }}><i className="dgl" aria-hidden="true" />
                  {[['dark', t('Koyu', 'Dark')], ['light', t('Açık', 'Light')]].map(([id, n]) => <button key={id} role="radio" aria-checked={theme === id} className={theme === id ? 'on' : ''} onClick={() => setTheme(id)}>{n}</button>)}
                </div></div>
              <div className="srow"><span>{t('Vurgu rengi', 'Accent color')}</span>
                <div className="dacc gld" role="radiogroup" aria-label={t('Vurgu rengi', 'Accent color')}><i className="dgl" aria-hidden="true" />
                  {ACCENTS.map(([c, n]) => <button key={c} role="radio" aria-checked={accent === c} aria-label={n} title={n} className={accent === c ? 'on' : ''} style={{ '--c': c }} onClick={() => setAccent(c)} />)}
                </div></div>
              <p>{t("\"Sistem\" teması Windows'a uyar. Hazır renklerin yanındaki gökkuşağı düğmesi renk paletini açar; Windows'ta görev çubuğu ve tepsi simgesinin rengi de seçilir. Windows 11'de pencere arkası Mica ile yarı saydam; Android 12+'da vurgu rengi duvar kâğıdından gelir.", 'The "System" theme follows Windows. The rainbow button next to the preset colors opens a color picker; on Windows you can also pick the color of the taskbar and tray icon. On Windows 11 the window is translucent with Mica; on Android 12+ the accent color comes from your wallpaper.')}</p>
            </div>}

            {show('file') && <div className="sc">
              {head('file', t('Ayarlar dosyası', 'Settings file'))}
              <p>{t('Ayarlarını bir dosyaya kaydet, başka bir bilgisayara ya da telefona taşı.', 'Save your settings to a file and move them to another computer or phone.')}</p>
              <div className="dfm"><button className="dbtn" style={{ flex: 1 }} onClick={() => { toast(t('Kaydedildi: İndirilenler\\LocalDNS-ayarlar.json', 'Saved: Downloads\\LocalDNS-settings.json')); demo.log(t('[OK] Ayarlar İndirilenler klasörüne kaydedildi.', '[OK] Settings saved to the Downloads folder.')); }}>{t('Dışa aktar', 'Export')}</button><button className="dbtn" style={{ flex: 1 }} onClick={() => demo.log(t('[i] İçe aktarmak için bir LocalDNS ayar dosyası seç.', '[i] Choose a LocalDNS settings file to import.'))}>{t('İçe aktar', 'Import')}</button></div>
            </div>}

            {show('fix') && <div className="sc">
              {head('fix', t('Onarım', 'Repair'))}
              <p>{t('Program çökerse ya da internet gitmişse DNS ve proxy ayarını eski hâline döndürür.', 'If the app crashed or the internet is gone, this restores the DNS and proxy settings.')}</p>
              <button className="dbtn" onClick={() => { demo.repair(); toast(t('DNS ve proxy ayarı eski hâline döndürüldü.', 'DNS and proxy settings restored.')); }}>{t("DNS'i onar", 'Repair DNS')}</button>
            </div>}

            {!Object.keys(SEARCH).some(show) && <div className="sqe">{t('Sonuç yok.', 'No results.')}</div>}
          </div>
        )}

        {tab === 'stat' && (
          <div className="pane sp">
            <div className="lb">{TODAY}</div>
            <div className="kp">
              {[[233 + adCount, t('Reklam engellendi', 'Ads blocked')], [threat ? 2 : 0, t('Zararlı site engellendi', 'Malicious sites blocked')], [96 + tunnels, t('Tünelden açıldı', 'Opened via tunnel')], [3012 + queries, t('DNS sorgusu', 'DNS queries')]].map(([n, l]) => <div key={l}><b>{n.toLocaleString(locale)}</b><span>{l}</span></div>)}
            </div>
            <div className="sc">
              <b>{t('Engellenen (son 7 gün)', 'Blocked (last 7 days)')}</b>
              <div className="ch" role="img" aria-label={t('Son 7 günde engellenen reklam ve zararlı siteler', 'Ads and malicious sites blocked in the last 7 days')}>
                {[...WEEK, [TODAY, 233 + adCount]].map(([d, n]) => <div key={d}><i style={{ height: `${Math.round(n / 620 * 100)}%` }} />{d === TODAY && <em style={{ bottom: `calc(${Math.round(n / 620 * 100)}% + 3px)` }}>{n}</em>}</div>)}
              </div>
              <div className="cx">{[...WEEK.map(([d]) => d), TODAY].map((d) => <span key={d}>{d}</span>)}</div>
            </div>
            <div className="sc">
              <b>{t('En çok engellenen reklam siteleri', 'Most blocked ad sites')}</b>
              <div>{TOP.map(([k, n]) => <div className="tl" key={k}><span>{k}</span><b>{n}</b></div>)}</div>
            </div>
            <p className="dim" style={{ fontSize: 11, color: 'var(--a-mut)', textAlign: 'center' }}>{t('Örnek sayılar. Gerçek sayılar yalnızca senin cihazında tutulur.', 'Example numbers. Real counts stay only on your device.')}</p>
          </div>
        )}

        {tab === 'log' && (
          <div className="pane sp">
            <div className="sc">
              <b>{t('Son engellenenler', 'Recently blocked')}</b>
              <p>{t('Bir site bozulduysa "İzin ver"e bas; yeniden bağlanmadan açılır.', 'If a site breaks, press "Allow"; it opens without reconnecting.')}</p>
              <div>{blocked.length ? blocked.slice(0, 3).map((x) => (
                <div className="tl bl" key={x.name}><span>{x.name}{x.count > 1 && <small> ×{x.count}</small>}</span><button className="dbtn" onClick={() => demo.allow(x.name)}>{t('İzin ver', 'Allow')}</button></div>
              )) : <div className="tl"><span className="dim">{on ? (ad ? t('Henüz engellenen yok.', 'Nothing blocked yet.') : t('Reklam engelleyici kapalı.', 'Ad blocker is off.')) : t('Bağlanınca burada görünür.', 'Shows up here once connected.')}</span></div>}</div>
            </div>
            <div className="sc">
              <div className="scr"><b>{t('Sorun raporu', 'Problem report')}</b><button className="dbtn" onClick={() => toast(t('Sorun raporu panoya kopyalandı (demoda kopyalanmaz).', 'Problem report copied to clipboard (not in the demo).'))}>{t('Kopyala', 'Copy')}</button></div>
              <p>{t('Sürüm, ayar özeti ve son kayıtlar panoya kopyalanır. Ziyaret ettiğin siteler rapora girmez.', "Copies the version, settings summary and recent logs. The sites you visit aren't included.")}</p>
            </div>
            <div className="dst">
              {[[queries, t('DNS sorgusu', 'DNS queries')], [tunnels, t('tünel', 'tunnels')], [0, t('hata', 'errors')]].map(([n, l]) => <div key={l}><b>{n}</b><span>{l}</span></div>)}
            </div>
            <div className="lch gld" role="group" aria-label={t('Log süzgeci', 'Log filter')}><i className="dgl" aria-hidden="true" />
              {[['all', t('Tümü', 'All'), entries.length], ['ok', t('Başarılı', 'Success'), counts.ok || 0], ['wn', t('Uyarılar', 'Warnings'), (counts.wn || 0) + (counts.er || 0)], ['in', t('Bilgi', 'Info'), counts.in || 0]].map(([id, n, c]) => (
                <button key={id} aria-pressed={chip === id} className={chip === id ? 'on' : ''} onClick={() => setChip(id)}>{n}<em>{c}</em></button>
              ))}
            </div>
            <div className="tlg" role="log" aria-live="polite">
              {entries.filter((e) => chip === 'all' || e.k === chip || (chip === 'wn' && e.k === 'er')).slice(-30).reverse().map((e) => (
                <div className={`le ${e.k}`} key={e.id}><time>{e.t}</time><i /><span>{e.text}</span></div>
              ))}
            </div>
          </div>
        )}
      </div>
      <div className={`toast ${toastMsg ? 'show' : ''}`} role="status">{toastMsg}</div>
    </div>
  );
}
