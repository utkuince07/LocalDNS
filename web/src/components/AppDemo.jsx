import { useRef, useState } from 'react';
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
const TABS = [['home', 'Ana sayfa'], ['set', 'Ayarlar'], ['log', 'Loglar']];
const VERDICT = 'Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: acil veri (ilk bayt), acil veri (ad içinde).';

export default function AppDemo({ demo }) {
  const { state, mode, tab, method, uptime, queries, voice, logs, ad, adLevel, adCount, dns, upd, tunnels } = demo;
  const on = state === 'açık';
  const busy = state === 'başlıyor' || state === 'duruyor';
  const cls = on ? 'on' : busy ? 'busy' : '';
  const modeName = MODES.find((m) => m.id === mode).name;
  const [zapret, setZapret] = useState(false);
  const [site, setSite] = useState('ornek-site.com');
  const [test, setTest] = useState(null); // null | 'run' | 'done'
  const [flash, setFlash] = useState(false);
  const setRef = useRef(null);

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
    <div className="app" role="group" aria-label="LocalDNS canlı demo penceresi">
      <div className="tb" aria-hidden="true"><i /><span>LocalDNS</span><b>–</b><b>□</b><b>✕</b></div>
      <div className="ab">
        <div className="ah">
          <span className="logo sm"><Icon name="node" size={15} strokeWidth={2.2} /></span>LocalDNS
          <button className="upl" onClick={openUpdate} title="En son sürümü kullanıyorsun (yeşil). Yeni sürüm gelince turuncu yanar." aria-label="Güncelleme durumu: en son sürüm"><i /></button>
          <em><Icon name="power" size={16} /></em>
        </div>
        <div className="tabs" role="tablist" aria-label="Demo sekmeleri">
          {TABS.map(([id, label]) => (
            <button key={id} role="tab" aria-selected={tab === id} className={tab === id ? 'on' : ''} onClick={() => demo.setTab(id)}>{label}</button>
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
                  <div><span>Ses sunucusu</span><b>{voice ? <><i>Doğrudan</i> <small>· güvenli DNS</small></> : <small>Bir ses kanalına gir</small>}</b></div>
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
              <p>{upd === 'latest' ? <><span className="okc">En son sürümü kullanıyorsun.</span> Yeni sürüm gelince sağ üstteki ışık turuncu yanar; "Bu sürümü kur" onu indirir, doğrular ve kurar.</> : 'Kendiliğinden bir şey indirilmez. Denetle, istediğin sürümü seç.'}</p>
              <button className="dbtn" onClick={demo.checkUpdate} disabled={upd === 'checking'}>{upd === 'checking' ? 'Denetleniyor…' : 'Güncellemeleri denetle'}</button>
            </div>

            <div className="sc">
              <b>DNS sunucusu</b>
              <p>Sorgular şifreli (DoH) olarak seçtiğin sunuculara aynı anda sorulur, en hızlı cevap kullanılır.</p>
              <div className="sg four" role="group" aria-label="DNS sunucuları">
                {DNS_LIST.map(([id, name]) => (
                  <button key={id} aria-pressed={dns.includes(id)} className={dns.includes(id) ? 'on' : ''} onClick={() => demo.toggleDns(id)}>{name}</button>
                ))}
              </div>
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
              <div className="scr"><b>Ses düzeltmesi (zapret)</b><button className={`dsw ${zapret ? 'on' : ''}`} role="switch" aria-checked={zapret} aria-label="Ses düzeltmesi" onClick={() => setZapret(!zapret)} /></div>
              <p>Varsayılan olarak kapalı; yalnızca Discord'da ses yine de bağlanmazsa açılır. Yöntem:</p>
              <div className="sg" role="radiogroup" aria-label="Ses aşma yöntemi">
                {METHODS.map((x) => (
                  <button key={x.n} role="radio" aria-checked={method === x.n} className={method === x.n ? 'on' : ''}
                    onClick={() => demo.setMethod(x.n)}>{x.n} · {x.name}</button>
                ))}
              </div>
              <p>{METHODS[method - 1].text}</p>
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

        {tab === 'log' && (
          <div className="pane">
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
