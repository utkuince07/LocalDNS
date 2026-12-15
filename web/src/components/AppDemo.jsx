import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import { APP, SITETEST } from '../data.js';
import { formatUptime, DNS_LIST, AD_LEVELS } from '../useAppDemo.js';

const BIG = { 'kapalı': 'Kapalı', 'başlıyor': 'Bağlanıyor…', 'açık': 'Bağlı', 'duruyor': 'Kesiliyor…' };
const SUB = 'Discord ve engelli siteler açılıyor. Engelli siteler kendiliğinden algılanıp tünelden geçiyor.';
const REACH = [
  ['head', 'Discord', 'Yazı, sesli ve görüntülü sohbet'],
  ['globe', 'Engelli siteler', 'Kendiliğinden algılanır, tünelden açılır'],
  ['shield', 'Güvenli DNS', "Adresler sağlayıcının DNS'i yerine şifreli çözülür"],
];
const TABS = [['home', 'Ana sayfa'], ['set', 'Ayarlar'], ['stat', 'İstatistik'], ['log', 'Loglar']];
// Uygulamadaki sekme simgeleriyle aynı
const TAB_ICONS = {
  home: <><path d="M3.5 10.5 12 3.5l8.5 7" /><path d="M5.5 9v11h4.5v-6h4v6h4.5V9" /></>,
  set: <><path d="M4 7h9M17 7h3M4 17h3M11 17h9" /><circle cx="15" cy="7" r="2.2" /><circle cx="9" cy="17" r="2.2" /></>,
  stat: <><path d="M3.5 20.5h17" /><rect x="5" y="11" width="3.4" height="6.5" rx="1" /><rect x="10.3" y="5" width="3.4" height="12.5" rx="1" /><rect x="15.6" y="8.5" width="3.4" height="9" rx="1" /></>,
  log: <><rect x="4.5" y="3.5" width="15" height="17" rx="2.5" /><path d="M8.5 8.5h7M8.5 12h7M8.5 15.5h4" /></>,
};
// İstatistik sekmesi için örnek sayılar (son 7 gün; bugün canlı sayaçla artar)
const WEEK = [['Cum', 418], ['Cmt', 515], ['Paz', 602], ['Pzt', 377], ['Sal', 461], ['Çar', 388]];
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
const ACCENTS = [['#2dd4bf', 'Turkuaz'], ['#60a5fa', 'Mavi'], ['#a78bfa', 'Mor'], ['#f472b6', 'Pembe'], ['#fb923c', 'Turuncu'], ['#4ade80', 'Yeşil']];
const KIND = (t) => (t.startsWith('[OK]') ? 'ok' : t.startsWith('[!]') || t.startsWith('[UYARI]') ? 'wn' : t.startsWith('[HATA]') ? 'er' : 'in');
const VERDICT = 'Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: acil veri (ilk bayt), acil veri (ad içinde).';

export default function AppDemo({ demo }) {
  const { state, tab, uptime, queries, voice, logs, ad, adLevel, adCount, dns, upd, tunnels, blocked } = demo;
  const on = state === 'açık';
  const busy = state === 'başlıyor' || state === 'duruyor';
  const cls = on ? 'on' : busy ? 'busy' : '';
  const [site, setSite] = useState('ornek-site.com');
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
  const toastT = useRef(0);
  const toast = (m) => { setToastMsg(m); clearTimeout(toastT.current); toastT.current = setTimeout(() => setToastMsg(''), 2600); };
  useEffect(() => () => clearTimeout(toastT.current), []);
  // Kayan seçim: tek seçimli gruplarda seçili düğmenin vurgusu, sekmelerdeki gibi kayarak gider
  const rootRef = useRef(null);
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
    upd: 'güncelleme sürüm', start: 'başlangıç uyarılar windows açılınca bağlan kısayol', dns: 'dns sunucusu cloudflare google quad9 adguard hız otomatik',
    ad: 'reklam engelleyici liste', thr: 'zararlı site koruması oltalama virüs', look: 'görünüm tema vurgu rengi koyu açık dil',
    file: 'ayarlar dosyası dışa içe aktar', test: 'site testi engel', fix: 'onarım dns proxy',
  };
  const ql = q.trim().toLocaleLowerCase('tr');
  const show = (id) => !ql || SEARCH[id].includes(ql);
  const head = (id, title, extra) => (
    <div className="scr"><span className="hd"><span className="hi"><svg viewBox="0 0 24 24" aria-hidden="true">{HI[id]}</svg></span><b>{title}</b></span>{extra}</div>
  );
  const grp = (label, ids) => ids.some(show) && <div className="grp">{label}</div>;
  const entries = logs.map((l) => { const [t, ...r] = l.split('  '); const text = r.join('  '); return { t, text: text.replace(/^\[(OK|i|!|UYARI|HATA)\]\s*/, ''), k: KIND(text) }; });
  const counts = entries.reduce((c, e) => ({ ...c, [e.k]: (c[e.k] || 0) + 1 }), {});

  const sw = (label, value, set, logOn, logOff) => (
    <button className={`dsw ${value ? 'on' : ''}`} role="switch" aria-checked={value} aria-label={label}
      onClick={() => { set(!value); demo.log(!value ? logOn : logOff); }} />
  );

  const measure = () => {
    setSpeed('run');
    setTimeout(() => { setSpeed('done'); demo.log('[OK] DNS hızı: Cloudflare 18 ms · Quad9 27 ms · Google 31 ms · AdGuard 44 ms'); }, 1200);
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
      demo.log(`[i] Site testi ${site.trim()}: adına (SNI) bakılarak engelleniyor; acil veri yöntemleri açıyor.`);
    }, 1400);
  };

  return (
    <div className={`app ${theme === 'light' ? 'light' : ''} ${on ? 'st-on' : busy ? 'st-busy' : ''}`} style={{ '--a-ac': accent, '--a-ach': accent }} role="group" aria-label="LocalDNS canlı demo penceresi" ref={rootRef}>
      <div className="tb" aria-hidden="true"><i /><span>LocalDNS</span><b>–</b><b>□</b><b>✕</b></div>
      <div className="ab">
        <div className="ah">
          <span className="logo sm"><Icon name="node" size={15} strokeWidth={2.2} /></span>LocalDNS
          <button className="upl" onClick={openUpdate} title="En son sürümü kullanıyorsun (yeşil). Yeni sürüm gelince turuncu yanar." aria-label="Güncelleme durumu: en son sürüm"><i /></button>
          <em><Icon name="power" size={16} /></em>
        </div>
        <div className="tabs" role="tablist" aria-label="Demo sekmeleri" style={{ '--i': TABS.findIndex(([id]) => id === tab) }}>
          <i className="ind" aria-hidden="true" />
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
                  aria-label={on ? 'Bağlantıyı kes' : 'Bağlan'}>
                  <Icon name="power" size={34} strokeWidth={2.2} />
                </button>
              </div>
              <strong className={cls} aria-live="polite">{BIG[state]}</strong>
              {on && <small>{SUB}</small>}
              <u>{on ? 'Kesmek için dokun' : busy ? 'Bekleyin…' : 'Bağlanmak için dokun'}</u>
              <ul className={`rch ${on ? 'on' : ''}`}>
                {REACH.map(([ic, t, d]) => (
                  <li key={t}><span><Icon name={ic} size={17} /></span><div><b>{t}</b><small>{d}</small></div></li>
                ))}
              </ul>
            </div>
            {on && <div className="lb">Durum</div>}
            {on ? (
              <div className="ti">
                <>
                  <div className="w"><span>Engelli siteler</span><b><i>{tunnels ? `${Math.min(tunnels, 3)} engelli site tünelden açılıyor` : 'Henüz engelli site açılmadı'}</i></b></div>
                  <div className="w"><span>Tarayıcı</span><b><i>Proxy'yi kullanıyor</i> <small>· {queries} bağlantı</small></b></div>
                </>
                <div className="w"><span>Ses sunucusu</span><b>{voice ? <><i>Doğrudan</i> <small>· 38 ms · güvenli DNS</small></> : <small>Bir ses kanalına gir</small>}</b></div>
                <div><span>Çalışma süresi</span><b>{formatUptime(uptime)}</b></div>
                <div><span>DNS sorgusu</span><b>{queries}</b></div>
              </div>
            ) : <div className="tip0">Bağlanınca durum bilgileri burada görünür.</div>}
          </div>
        )}

        {tab === 'set' && (
          <div className="pane sp" ref={setRef}>
            <label className="srch"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true"><circle cx="11" cy="11" r="6.5" /><path d="m16 16 4 4" /></svg><input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Ayarlarda ara" aria-label="Ayarlarda ara" spellCheck={false} /></label>

            {grp('Bağlantı', ['dns', 'start'])}
            {show('dns') && <div className="sc">
              {head('dns', 'DNS sunucusu')}
              <p>Sorgular şifreli (DoH) olarak seçtiğin sunuculara aynı anda sorulur, en hızlı cevap kullanılır.</p>
              <div className="srow"><span>Otomatik seç<small>Her bağlanışta en hızlı iki sunucu.</small></span>{sw('DNS sunucusunu otomatik seç', dnsAuto, setDnsAuto, '[OK] DNS sunucusu her bağlanışta otomatik seçilecek.', '[i] DNS otomatik seçimi kapatıldı.')}</div>
              <div className="sg four" role="group" aria-label="DNS sunucuları" style={dnsAuto ? { opacity: 0.45 } : undefined}>
                {DNS_LIST.map(([id, name]) => (
                  <button key={id} aria-pressed={dns.includes(id)} className={dns.includes(id) ? 'on' : ''} onClick={() => { setDnsAuto(false); demo.toggleDns(id); }}>{name}</button>
                ))}
              </div>
              <button className="dbtn" onClick={measure} disabled={speed === 'run'}>{speed === 'run' ? 'Ölçülüyor…' : 'Hızı ölç'}</button>
              {speed === 'done' && <div className="spd">
                {SPEED.map(([n, ms]) => <div key={n}><span>{n}</span><i style={{ width: `${Math.round(ms / 44 * 100)}%` }} /><span>{ms} ms</span></div>)}
              </div>}
            </div>}

            {show('start') && <div className="sc">
              {head('start', 'Başlangıç ve uyarılar')}
              <div className="srow"><span>Windows açılınca başlat<small>Kapalıyken LocalDNS'i sen açarsın.</small></span>{sw('Windows açılınca başlat', autoStart, setAutoStart, '[OK] Windows açılınca tepside başlayacak.', '[i] Açılışta başlatma kapatıldı.')}</div>
              <div className="srow"><span>Açılınca bağlan<small>Son seçilen modla kendiliğinden bağlanır.</small></span>{sw('Açılınca bağlan', autoConn, setAutoConn, '[OK] Açılınca bağlanacak.', '[i] Açılınca bağlanma kapatıldı.')}</div>
              <div className="srow"><span>Kısayol tuşu: Ctrl+Alt+D<small>Pencereyi açmadan bağlan ya da kes.</small></span>{sw('Kısayol tuşu', hotkey, setHotkey, '[OK] Kısayol tuşu açık: Ctrl+Alt+D bağlar ya da keser.', '[i] Kısayol tuşu kapatıldı.')}</div>
              <div className="srow"><span>Bağlantı uyarıları<small>Bağlantı koparsa ve geri gelirse bildirim.</small></span>{sw('Bağlantı uyarıları', notify, setNotify, '[OK] Bağlantı uyarıları açık.', '[i] Bağlantı uyarıları kapatıldı.')}</div>
            </div>}

            {grp('Koruma', ['ad', 'thr', 'test'])}
            {show('ad') && <div className="sc">
              {head('ad', 'Reklam engelleyici', <button className={`dsw ${ad ? 'on' : ''}`} role="switch" aria-checked={ad} aria-label="Reklam engelleyici" onClick={() => demo.setAd(!ad)} />)}
              <p>Bağlıyken reklam ve izleme adreslerini DNS'te keser; tarayıcıda ve uygulamalarda çalışır.</p>
              <div className="sg two gld" role="radiogroup" aria-label="Engel listesi"><i className="dgl" aria-hidden="true" />
                {Object.entries(AD_LEVELS).map(([id, [name]]) => (
                  <button key={id} role="radio" aria-checked={adLevel === id} className={adLevel === id ? 'on' : ''} onClick={() => demo.setAdLevel(id)}>{name}</button>
                ))}
              </div>
              <p>{ad ? <><span className="okc">Açık</span> · {AD_LEVELS[adLevel][1]} adres{on ? ` · ${adCount} reklam engellendi` : ''}</> : 'Kapalı.'}</p>
            </div>}

            {show('thr') && <div className="sc">
              {head('thr', 'Zararlı site koruması', sw('Zararlı site koruması', threat, setThreat, '[OK] Zararlı site koruması açıldı (262.879 adres).', '[i] Zararlı site koruması kapatıldı.'))}
              <p>Dolandırıcılık, oltalama (sahte banka / giriş sayfası) ve virüs dağıtan sitelere bağlanmadan keser.</p>
              <p>{threat ? <><span className="okc">Açık</span> · 262.879 adres</> : 'Kapalı.'}</p>
            </div>}

            {show('test') && <div className="sc">
              {head('test', 'Site testi')}
              <p>Açılmayan bir siteyi yaz: engelin türü bulunur.</p>
              <form className="dfm" onSubmit={runTest}>
                <input value={site} onChange={(e) => { setSite(e.target.value); setTest(null); }} aria-label="Site adresi" spellCheck={false} />
                <button className="dbtn pri" disabled={test === 'run'}>{test === 'run' ? 'Test ediliyor…' : 'Test et'}</button>
              </form>
              {test === 'done' && <div className="dres">
                <p className="okc">{VERDICT}</p>
                {SITETEST.map(([k, v, c]) => <div className="drow" key={k}><span>{k}</span><b className={c}>{v}</b></div>)}
              </div>}
            </div>}

            {grp('Uygulama', ['upd', 'look', 'file', 'fix'])}
            {show('upd') && <div className={`sc ${flash ? 'fl' : ''}`}>
              {head('upd', 'Güncelleme', <small className="dim">{APP.version ? `v${APP.version}` : ''}</small>)}
              <p>{upd === 'latest' ? <><span className="okc">En son sürümü kullanıyorsun.</span> Yeni sürüm gelince sağ üstteki ışık turuncu yanar; "Bu sürümü kur" onu indirir, doğrular ve kurar.</> : 'Kendiliğinden bir şey indirilmez. Denetle; yeni sürüm varsa burada görünür.'}</p>
              <button className="dbtn" onClick={demo.checkUpdate} disabled={upd === 'checking'}>{upd === 'checking' ? 'Denetleniyor…' : 'Güncellemeleri denetle'}</button>
            </div>}

            {show('look') && <div className="sc">
              {head('look', 'Görünüm')}
              <div className="srow"><span>Tema</span>
                <div className="sg two gld" role="radiogroup" aria-label="Tema" style={{ width: 150 }}><i className="dgl" aria-hidden="true" />
                  {[['dark', 'Koyu'], ['light', 'Açık']].map(([id, n]) => <button key={id} role="radio" aria-checked={theme === id} className={theme === id ? 'on' : ''} onClick={() => setTheme(id)}>{n}</button>)}
                </div></div>
              <div className="srow"><span>Vurgu rengi</span>
                <div className="dacc gld" role="radiogroup" aria-label="Vurgu rengi"><i className="dgl" aria-hidden="true" />
                  {ACCENTS.map(([c, n]) => <button key={c} role="radio" aria-checked={accent === c} aria-label={n} title={n} className={accent === c ? 'on' : ''} style={{ '--c': c }} onClick={() => setAccent(c)} />)}
                </div></div>
              <p>"Sistem" teması Windows'a uyar. Windows 11'de pencere arkası Mica ile yarı saydam; Android 12+'da vurgu rengi duvar kâğıdından gelir.</p>
            </div>}

            {show('file') && <div className="sc">
              {head('file', 'Ayarlar dosyası')}
              <p>Ayarlarını bir dosyaya kaydet, başka bir bilgisayara ya da telefona taşı.</p>
              <div className="dfm"><button className="dbtn" style={{ flex: 1 }} onClick={() => { toast('Kaydedildi: İndirilenler\\LocalDNS-ayarlar.json'); demo.log('[OK] Ayarlar İndirilenler klasörüne kaydedildi.'); }}>Dışa aktar</button><button className="dbtn" style={{ flex: 1 }} onClick={() => demo.log('[i] İçe aktarmak için bir LocalDNS ayar dosyası seç.')}>İçe aktar</button></div>
            </div>}

            {show('fix') && <div className="sc">
              {head('fix', 'Onarım')}
              <p>Program çökerse ya da internet gitmişse DNS ve proxy ayarını eski hâline döndürür.</p>
              <button className="dbtn" onClick={() => { demo.repair(); toast('DNS ve proxy ayarı eski hâline döndürüldü.'); }}>DNS'i onar</button>
            </div>}

            {!Object.keys(SEARCH).some(show) && <div className="sqe">Sonuç yok.</div>}
          </div>
        )}

        {tab === 'stat' && (
          <div className="pane sp">
            <div className="lb">Bugün</div>
            <div className="kp">
              {[[233 + adCount, 'Reklam engellendi'], [threat ? 2 : 0, 'Zararlı site engellendi'], [96 + tunnels, 'Tünelden açıldı'], [3012 + queries, 'DNS sorgusu']].map(([n, l]) => <div key={l}><b>{n.toLocaleString('tr-TR')}</b><span>{l}</span></div>)}
            </div>
            <div className="sc">
              <b>Engellenen (son 7 gün)</b>
              <div className="ch" role="img" aria-label="Son 7 günde engellenen reklam ve zararlı siteler">
                {[...WEEK, ['Bugün', 233 + adCount]].map(([d, n]) => <div key={d}><i style={{ height: `${Math.round(n / 620 * 100)}%` }} />{d === 'Bugün' && <em style={{ bottom: `calc(${Math.round(n / 620 * 100)}% + 3px)` }}>{n}</em>}</div>)}
              </div>
              <div className="cx">{[...WEEK.map(([d]) => d), 'Bugün'].map((d) => <span key={d}>{d}</span>)}</div>
            </div>
            <div className="sc">
              <b>En çok engellenen reklam siteleri</b>
              <div>{TOP.map(([k, n]) => <div className="tl" key={k}><span>{k}</span><b>{n}</b></div>)}</div>
            </div>
            <p className="dim" style={{ fontSize: 11, color: 'var(--a-mut)', textAlign: 'center' }}>Örnek sayılar. Gerçek sayılar yalnızca senin cihazında tutulur.</p>
          </div>
        )}

        {tab === 'log' && (
          <div className="pane sp">
            <div className="sc">
              <b>Son engellenenler</b>
              <p>Bir site bozulduysa "İzin ver"e bas; yeniden bağlanmadan açılır.</p>
              <div>{blocked.length ? blocked.slice(0, 3).map((x) => (
                <div className="tl bl" key={x.name}><span>{x.name}{x.count > 1 && <small> ×{x.count}</small>}</span><button className="dbtn" onClick={() => demo.allow(x.name)}>İzin ver</button></div>
              )) : <div className="tl"><span className="dim">{on ? (ad ? 'Henüz engellenen yok.' : 'Reklam engelleyici kapalı.') : 'Bağlanınca burada görünür.'}</span></div>}</div>
            </div>
            <div className="sc">
              <div className="scr"><b>Sorun raporu</b><button className="dbtn" onClick={() => toast('Sorun raporu panoya kopyalandı (demoda kopyalanmaz).')}>Kopyala</button></div>
              <p>Sürüm, ayar özeti ve son kayıtlar panoya kopyalanır. Ziyaret ettiğin siteler rapora girmez.</p>
            </div>
            <div className="dst">
              {[[queries, 'DNS sorgusu'], [tunnels, 'tünel'], [0, 'hata']].map(([n, l]) => <div key={l}><b>{n}</b><span>{l}</span></div>)}
            </div>
            <div className="lch gld" role="group" aria-label="Log süzgeci"><i className="dgl" aria-hidden="true" />
              {[['all', 'Tümü', entries.length], ['ok', 'Başarılı', counts.ok || 0], ['wn', 'Uyarılar', (counts.wn || 0) + (counts.er || 0)], ['in', 'Bilgi', counts.in || 0]].map(([id, n, c]) => (
                <button key={id} aria-pressed={chip === id} className={chip === id ? 'on' : ''} onClick={() => setChip(id)}>{n}<em>{c}</em></button>
              ))}
            </div>
            <div className="tlg" role="log" aria-live="polite">
              {entries.filter((e) => chip === 'all' || e.k === chip || (chip === 'wn' && e.k === 'er')).slice(-30).reverse().map((e, i) => (
                <div className={`le ${e.k}`} key={entries.length - i}><time>{e.t}</time><i /><span>{e.text}</span></div>
              ))}
            </div>
          </div>
        )}
      </div>
      <div className={`toast ${toastMsg ? 'show' : ''}`} role="status">{toastMsg}</div>
    </div>
  );
}
