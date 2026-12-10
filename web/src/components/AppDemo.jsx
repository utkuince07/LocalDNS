import Icon from './Icons.jsx';
import { MODES, METHODS } from '../data.js';
import { formatUptime } from '../useAppDemo.js';

const BIG = { 'kapalı': 'Kapalı', 'başlıyor': 'Bağlanıyor…', 'açık': 'Bağlı', 'duruyor': 'Kesiliyor…' };
const SUB = {
  discord: 'Discord adresleri yönlendiriliyor; diğer her şey normal.',
  oyun: 'riotgames.com yönlendiriliyor; diğer her şey normal.',
  web: 'Tarayıcıda Discord ve oyun adresleri yönlendiriliyor.',
};
const DESC = {
  discord: "Yalnızca Discord adresleri yönlendirilir (ses dahil). Diğer her şey normal DNS'i kullanır.",
  oyun: "Yalnızca Ayarlar'dan eklediğin oyun adresleri yönlendirilir.",
  web: "Yalnızca tarayıcı: Discord ve oyun adresleri tarayıcıda açılır. DNS'e dokunmaz.",
};
const TABS = [['home', 'Ana sayfa'], ['set', 'Ayarlar'], ['log', 'Loglar']];

export default function AppDemo({ demo }) {
  const { state, mode, tab, method, uptime, queries, voice, logs } = demo;
  const on = state === 'açık';
  const busy = state === 'başlıyor' || state === 'duruyor';
  const cls = on ? 'on' : busy ? 'busy' : '';
  const modeName = MODES.find((m) => m.id === mode).name;

  return (
    <div className="app" role="group" aria-label="LocalDNS canlı demo penceresi">
      <div className="tb" aria-hidden="true"><i /><span>LocalDNS</span><b>–</b><b>□</b><b>✕</b></div>
      <div className="ab">
        <div className="ah"><span className="logo sm"><Icon name="node" size={15} strokeWidth={2.2} /></span>LocalDNS<em><Icon name="power" size={16} /></em></div>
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
                {mode === 'discord' && <>
                  <div><span>Ses sunucusu</span><b>{voice ? <><i>Doğrudan</i> <small>· güvenli DNS</small></> : <small>Bir ses kanalına gir</small>}</b></div>
                  <div><span>UDP ses aşması</span><b>Kapalı <small>· gerekirse Ayarlar'dan</small></b></div>
                </>}
                <div><span>Çalışma süresi</span><b>{formatUptime(uptime)}</b></div>
                <div><span>DNS sorgusu</span><b>{queries}</b></div>
              </div>
            ) : <div className="tip0">Bağlanınca durum bilgileri burada görünür.</div>}
          </div>
        )}

        {tab === 'set' && (
          <div className="pane">
            <div className="sc">
              <b>Ses düzeltmesi (zapret)</b>
              <p>Varsayılan olarak kapalı; yalnızca ses yine de bağlanmazsa açılır. Yöntem:</p>
              <div className="sg" role="radiogroup" aria-label="Ses aşma yöntemi">
                {METHODS.map((x) => (
                  <button key={x.n} role="radio" aria-checked={method === x.n} className={method === x.n ? 'on' : ''}
                    onClick={() => demo.setMethod(x.n)}>{x.n} · {x.name}</button>
                ))}
              </div>
              <p>{METHODS[method - 1].text}</p>
            </div>
            <div className="sc"><b>Oyun alan adları</b><p><span className="chip">riotgames.com</span> <small>(örnek)</small></p></div>
          </div>
        )}

        {tab === 'log' && (
          <div className="pane">
            <pre className="lg" aria-live="polite">{logs.join('\n')}</pre>
          </div>
        )}
      </div>
    </div>
  );
}
