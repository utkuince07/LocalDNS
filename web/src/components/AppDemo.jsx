import { useEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import { APP, MODES, METHODS, SITETEST } from '../data.js';
import { formatUptime, DNS_LIST, AD_LEVELS } from '../useAppDemo.js';

const BIG = { 'kapalı': 'Kapalı', 'başlıyor': 'Bağlanıyor…', 'açık': 'Bağlı', 'duruyor': 'Kesiliyor…' };
const SUB = {
  discord: 'Discord adresleri yönlendiriliyor; diğer her şey normal.',
  web: 'Siteler güvenli DNS ve bölünmüş bağlantıyla açılıyor.',
};
const DESC = {
  discord: "Yalnızca Discord adresleri yönlendirilir (ses dahil). Diğer her şey normal DNS'i kullanır.",
  web: "Erişim engelli siteler için: bütün adresler güvenli DNS'ten çözülür, tarayıcıda bağlantı bölünür.",
};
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
const WIZ_SEC = 30;
const VERDICT = 'Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: acil veri (ilk bayt), acil veri (ad içinde).';

export default function AppDemo({ demo }) {
  const { state, mode, tab, method, uptime, queries, voice, logs, ad, adLevel, adCount, dns, upd, tunnels, blocked } = demo;
  const on = state === 'açık';
  const busy = state === 'başlıyor' || state === 'duruyor';
  const cls = on ? 'on' : busy ? 'busy' : '';
  const modeName = MODES.find((m) => m.id === mode).name;
  const [zapret, setZapret] = useState(false);
  const [site, setSite] = useState('ornek-site.com');
  const [test, setTest] = useState(null); // null | 'run' | 'done'
  const [flash, setFlash] = useState(false);
  const setRef = useRef(null);
  // Yeni ayarlar: açılışta başlatma ve bağlanma varsayılan olarak kapalı
  const [autoStart, setAutoStart] = useState(false);
  const [autoConn, setAutoConn] = useState(false);
  const [notify, setNotify] = useState(true);
  const [hotkey, setHotkey] = useState(false);
  const [report, setReport] = useState(false);
  const [dnsAuto, setDnsAuto] = useState(false);
  const [speed, setSpeed] = useState(null); // null | 'run' | 'done'
  const [threat, setThreat] = useState(false);
  const [theme, setTheme] = useState('dark');
  const [exported, setExported] = useState(false);
  const [wiz, setWiz] = useState(null); // { step, left } | { done: metin }
  const wizT = useRef(null);
  useEffect(() => () => clearInterval(wizT.current), []);
  // bağlantı kesilince deneme durur
  useEffect(() => {
    if (!on) { clearInterval(wizT.current); setWiz((w) => (w && w.step ? null : w)); }
  }, [on]);

  const sw = (label, value, set, logOn, logOff) => (
    <button className={`dsw ${value ? 'on' : ''}`} role="switch" aria-checked={value} aria-label={label}
      onClick={() => { set(!value); demo.log(!value ? logOn : logOff); }} />
  );

  const measure = () => {
    setSpeed('run');
    setTimeout(() => { setSpeed('done'); demo.log('[OK] DNS hızı: Cloudflare 18 ms · Quad9 27 ms · Google 31 ms · AdGuard 44 ms'); }, 1200);
  };

  // Ses yöntemlerini sırayla dener; kullanıcı "Ses geliyor"a basınca o yöntemde kalır
  const stopWiz = (text) => { clearInterval(wizT.current); setWiz(text ? { done: text } : null); };
  const startWiz = () => {
    if (!(on && mode === 'discord')) { setWiz({ done: 'Önce Discord modunda bağlan.' }); return; }
    if (!zapret) setZapret(true);
    let step = 1;
    let left = WIZ_SEC;
    setWiz({ step, left });
    demo.log('[i] Ses yöntemleri sırayla deneniyor: yöntem 1');
    clearInterval(wizT.current);
    wizT.current = setInterval(() => {
      left -= 1;
      if (left <= 0) {
        step += 1;
        left = WIZ_SEC;
        if (step > METHODS.length) { stopWiz('Hiçbir yöntem onaylanmadı; başlangıçtaki yönteme dönüldü.'); return; }
        demo.log(`[i] Ses yöntemi ${step} deneniyor`);
      }
      setWiz({ step, left });
    }, 1000);
  };
  const confirmWiz = () => {
    if (!wiz || !wiz.step) return;
    demo.setMethod(wiz.step);
    stopWiz(`Yöntem ${wiz.step} (${METHODS[wiz.step - 1].name}) kaydedildi.`);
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
    <div className={`app ${theme === 'light' ? 'light' : ''}`} role="group" aria-label="LocalDNS canlı demo penceresi">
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
              <button className={`pb ${cls}`} onClick={demo.toggle} disabled={busy}
                aria-label={on ? 'Bağlantıyı kes' : 'Bağlan'}>
                <Icon name="power" size={32} strokeWidth={2.2} />
              </button>
              <div>
                <strong className={cls} aria-live="polite">{BIG[state]}</strong>
                <small>{on ? `${modeName} modu etkin. ${SUB[mode]}` : DESC[mode]}</small>
                <u>{on ? 'Kesmek için dokun' : busy ? 'Bekleyin…' : 'Bağlanmak için dokun'}</u>
              </div>
            </div>
            <div className="lb">Mod</div>
            <div className="md" role="radiogroup" aria-label="Mod">
              {MODES.map((m) => (
                <button key={m.id} role="radio" aria-checked={mode === m.id} className={mode === m.id ? 'on' : ''}
                  disabled={state !== 'kapalı'} onClick={() => demo.setMode(m.id)}>
                  <Icon name={m.icon} size={19} /><b>{m.name}</b><small>{m.short}</small>
                </button>
              ))}
            </div>
            <div className="lb">Durum</div>
            {on ? (
              <div className="ti">
                {mode === 'web' && <>
                  <div className="w"><span>Engelli siteler</span><b><i>{tunnels ? `${Math.min(tunnels, 3)} engelli site tünelden açılıyor` : 'Henüz engelli site açılmadı'}</i></b></div>
                  <div className="w"><span>Tarayıcı</span><b><i>Proxy'yi kullanıyor</i> <small>· {queries} bağlantı</small></b></div>
                </>}
                {mode === 'discord' && <>
                  <div><span>Ses sunucusu</span><b>{voice ? <><i>Doğrudan</i> <small>· 38 ms · güvenli DNS</small></> : <small>Bir ses kanalına gir</small>}</b></div>
                  <div><span>UDP ses aşması</span><b>{zapret ? <i>Açık</i> : 'Kapalı'} <small>{zapret ? `· yöntem ${method}` : "· gerekirse Ayarlar'dan"}</small></b></div>
                </>}
                <div><span>Çalışma süresi</span><b>{formatUptime(uptime)}</b></div>
                <div><span>DNS sorgusu</span><b>{queries}</b></div>
              </div>
            ) : <div className="tip0">Bağlanınca durum bilgileri burada görünür.</div>}
          </div>
        )}

        {tab === 'set' && (
          <div className="pane sp" ref={setRef}>
            <div className={`sc ${flash ? 'fl' : ''}`}>
              <div className="scr"><b>Güncelleme</b><small className="dim">v{APP.version}</small></div>
              <p>{upd === 'latest' ? <><span className="okc">En son sürümü kullanıyorsun.</span> Yeni sürüm gelince sağ üstteki ışık turuncu yanar; "Bu sürümü kur" onu indirir, doğrular ve kurar.</> : 'Kendiliğinden bir şey indirilmez. Denetle; yeni sürüm varsa burada görünür.'}</p>
              <button className="dbtn" onClick={demo.checkUpdate} disabled={upd === 'checking'}>{upd === 'checking' ? 'Denetleniyor…' : 'Güncellemeleri denetle'}</button>
            </div>

            <div className="sc">
              <b>Başlangıç ve uyarılar</b>
              <div className="srow"><span>Windows açılınca başlat<small>Kapalıyken LocalDNS'i sen açarsın.</small></span>{sw('Windows açılınca başlat', autoStart, setAutoStart, '[OK] Windows açılınca tepside başlayacak.', '[i] Açılışta başlatma kapatıldı.')}</div>
              <div className="srow"><span>Açılınca bağlan<small>Son seçilen modla kendiliğinden bağlanır.</small></span>{sw('Açılınca bağlan', autoConn, setAutoConn, '[OK] Açılınca bağlanacak.', '[i] Açılınca bağlanma kapatıldı.')}</div>
              <div className="srow"><span>Kısayol tuşu: Ctrl+Alt+D<small>Pencereyi açmadan bağlan ya da kes.</small></span>{sw('Kısayol tuşu', hotkey, setHotkey, '[OK] Kısayol tuşu açık: Ctrl+Alt+D bağlar ya da keser.', '[i] Kısayol tuşu kapatıldı.')}</div>
              <div className="srow"><span>Bağlantı uyarıları<small>Bağlantı koparsa ve geri gelirse bildirim.</small></span>{sw('Bağlantı uyarıları', notify, setNotify, '[OK] Bağlantı uyarıları açık.', '[i] Bağlantı uyarıları kapatıldı.')}</div>
            </div>

            <div className="sc">
              <b>DNS sunucusu</b>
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
            </div>

            <div className="sc">
              <div className="scr"><b>Reklam engelleyici</b><button className={`dsw ${ad ? 'on' : ''}`} role="switch" aria-checked={ad} aria-label="Reklam engelleyici" onClick={() => demo.setAd(!ad)} /></div>
              <p>Bağlıyken reklam ve izleme adreslerini DNS'te keser; tarayıcıda ve uygulamalarda çalışır.</p>
              <div className="sg two" role="radiogroup" aria-label="Engel listesi">
                {Object.entries(AD_LEVELS).map(([id, [name]]) => (
                  <button key={id} role="radio" aria-checked={adLevel === id} className={adLevel === id ? 'on' : ''} onClick={() => demo.setAdLevel(id)}>{name}</button>
                ))}
              </div>
              <p>{ad ? <><span className="okc">Açık</span> · {AD_LEVELS[adLevel][1]} adres{on ? ` · ${adCount} reklam engellendi` : ''}</> : 'Kapalı.'}</p>
            </div>

            <div className="sc">
              <div className="scr"><b>Zararlı site koruması</b>{sw('Zararlı site koruması', threat, setThreat, '[OK] Zararlı site koruması açıldı (262.879 adres).', '[i] Zararlı site koruması kapatıldı.')}</div>
              <p>Dolandırıcılık, oltalama (sahte banka / giriş sayfası) ve virüs dağıtan sitelere bağlanmadan keser.</p>
              <p>{threat ? <><span className="okc">Açık</span> · 262.879 adres</> : 'Kapalı.'}</p>
            </div>

            <div className="sc">
              <div className="scr"><b>Ses düzeltmesi (zapret)</b><button className={`dsw ${zapret ? 'on' : ''}`} role="switch" aria-checked={zapret} aria-label="Ses düzeltmesi" onClick={() => setZapret(!zapret)} /></div>
              <p>Varsayılan olarak kapalı; yalnızca Discord'da ses yine de bağlanmazsa açılır. Yöntem:</p>
              <div className="sg" role="radiogroup" aria-label="Ses aşma yöntemi">
                {METHODS.map((x) => (
                  <button key={x.n} role="radio" aria-checked={method === x.n} className={method === x.n ? 'on' : ''}
                    onClick={() => demo.setMethod(x.n)}>{x.n} · {x.name}</button>
                ))}
              </div>
              <p>{METHODS[method - 1].text}</p>
              {wiz && wiz.step ? (
                <div className="wiz" aria-live="polite">
                  <span>Yöntem {wiz.step} deneniyor ({wiz.step}/{METHODS.length}) · {wiz.left} sn. Ses gelince "Ses geliyor"a bas.</span>
                  <div><button className="dbtn pri" onClick={confirmWiz}>Ses geliyor</button><button className="dbtn" onClick={() => stopWiz('Durduruldu.')}>Durdur</button></div>
                </div>
              ) : <>
                <button className="dbtn" onClick={startWiz}>Yöntemleri otomatik dene</button>
                {wiz && wiz.done && <p className="okc">{wiz.done}</p>}
              </>}
            </div>

            <div className="sc">
              <b>Görünüm</b>
              <div className="srow"><span>Tema</span>
                <div className="sg two" role="radiogroup" aria-label="Tema" style={{ width: 150 }}>
                  {[['dark', 'Koyu'], ['light', 'Açık']].map(([id, n]) => <button key={id} role="radio" aria-checked={theme === id} className={theme === id ? 'on' : ''} onClick={() => setTheme(id)}>{n}</button>)}
                </div></div>
              <p>Dil: Türkçe ya da English. "Sistem" seçilirse Windows'un temasına uyar.</p>
            </div>

            <div className="sc">
              <b>Ayarlar dosyası</b>
              <p>Ayarlarını bir dosyaya kaydet, başka bir bilgisayara ya da telefona taşı.</p>
              <div className="dfm"><button className="dbtn" style={{ flex: 1 }} onClick={() => { setExported(true); demo.log('[OK] Ayarlar İndirilenler klasörüne kaydedildi.'); }}>Dışa aktar</button><button className="dbtn" style={{ flex: 1 }} onClick={() => demo.log('[i] İçe aktarmak için bir LocalDNS ayar dosyası seç.')}>İçe aktar</button></div>
              {exported && <p className="okc">Kaydedildi: İndirilenler\LocalDNS-ayarlar.json</p>}
            </div>

            <div className="sc">
              <b>Site testi</b>
              <p>Açılmayan bir siteyi yaz: engelin türü bulunur.</p>
              <form className="dfm" onSubmit={runTest}>
                <input value={site} onChange={(e) => { setSite(e.target.value); setTest(null); }} aria-label="Site adresi" spellCheck={false} />
                <button className="dbtn pri" disabled={test === 'run'}>{test === 'run' ? 'Test ediliyor…' : 'Test et'}</button>
              </form>
              {test === 'done' && <div className="dres">
                <p className="okc">{VERDICT}</p>
                {SITETEST.map(([k, v, c]) => <div className="drow" key={k}><span>{k}</span><b className={c}>{v}</b></div>)}
              </div>}
            </div>

            <div className="sc">
              <b>Onarım</b>
              <p>Program çökerse ya da internet gitmişse DNS ve proxy ayarını eski hâline döndürür.</p>
              <button className="dbtn" onClick={demo.repair}>DNS'i onar</button>
            </div>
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
              <div className="scr"><b>Sorun raporu</b><button className="dbtn" onClick={() => setReport(true)}>Kopyala</button></div>
              <p>{report ? <span className="okc">Panoya kopyalanır (demoda kopyalanmaz). Ziyaret ettiğin siteler rapora girmez.</span> : 'Sürüm, ayar özeti ve son kayıtlar panoya kopyalanır.'}</p>
            </div>
            <div className="dst">
              {[[queries, 'DNS sorgusu'], [tunnels, 'tünel'], [0, 'hata']].map(([n, l]) => <div key={l}><b>{n}</b><span>{l}</span></div>)}
            </div>
            <pre className="lg" aria-live="polite">{logs.join('\n')}</pre>
          </div>
        )}
      </div>
    </div>
  );
}
