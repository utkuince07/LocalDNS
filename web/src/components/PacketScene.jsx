import { useState } from 'react';
import Icon from './Icons.jsx';

// Hero görseli: bir HTTPS bağlantısının ilk paketi (ClientHello) sağlayıcının filtresinden geçerken.
// Kapalıyken filtre adı okur ve keser; açıkken paket filtrenin okuyamayacağı biçimde gider.
const VIEWS = {
  off: {
    read: 'discord.com', verdict: 'Engellendi', bad: true,
    cap: "LocalDNS kapalı: filtre ClientHello'daki adı okuyor ve bağlantıyı kesiyor.",
  },
  record: {
    read: 'disc…', verdict: 'Ad eşleşmedi, geçti',
    cap: 'TLS kaydı bölme: ad iki kayda ayrılır, filtre yarım bir ad görür. Sunucu iki kaydı birleştirir.',
  },
  oob: {
    read: '16 61 03…', verdict: 'TLS değil, geçti',
    cap: 'Acil veri: araya bir bayt girer. Filtre paketi tanıyamaz; sunucunun işletim sistemi o baytı atar.',
  },
};

function Packet({ view, i }) {
  const style = { '--d': `${i * -2.25}s` };
  const cls = `pkt p${i}`;
  if (view === 'off') {
    return <div className={`${cls} stop`} style={style} aria-hidden="true"><span className="c">SNI · discord.com</span></div>;
  }
  if (view === 'record') {
    return <div className={`${cls} go`} style={style} aria-hidden="true"><span className="c">…disc</span><span className="c">ord.com…</span></div>;
  }
  return (
    <div className={`${cls} go`} style={style} aria-hidden="true">
      <span className="c">16</span><span className="c x">a</span><span className="c"><i className="hx">03 01 … </i>discord.com</span>
    </div>
  );
}

export default function PacketScene() {
  const [view, setView] = useState('oob');
  const v = VIEWS[view];
  const on = view !== 'off';
  return (
    <figure className="scene" aria-label="Paketin sağlayıcı filtresinden geçişi">
      <div className="sbar">
        <span className="stitle">Bir HTTPS bağlantısının ilk paketi</span>
        <div className="sseg" role="radiogroup" aria-label="Gösterim">
          {[['off', 'LocalDNS kapalı'], ['record', 'TLS kaydı bölme'], ['oob', 'Acil veri']].map(([id, label]) => (
            <button key={id} role="radio" aria-checked={view === id} className={view === id ? 'on' : ''} onClick={() => setView(id)}>{label}</button>
          ))}
        </div>
      </div>
      <div className={`track ${on ? 'is-on' : 'is-off'}`}>
        <div className="rail" />
        <div className="st left"><span className="sic"><Icon name="pc" size={26} /></span><b>Bilgisayarın</b><small>Discord, tarayıcı</small></div>
        <div className="gate">
          <div className="wall" />
          <div className="beam" />
          <div className={`read ${v.bad ? 'bad' : ''}`} aria-live="polite">
            <small>Sağlayıcının filtresi okuyor</small>
            <b>{v.read}</b>
            <span>{v.verdict}</span>
          </div>
        </div>
        <div className={`st right ${on ? 'lit' : ''}`}><span className="sic"><Icon name="server" size={26} /></span><b>discord.com</b><small>{on ? 'bağlantı kuruldu' : 'ulaşılamıyor'}</small></div>
        {[0, 1].map((i) => <Packet key={`${view}${i}`} view={view} i={i} />)}
      </div>
      <figcaption className="scap">{v.cap}</figcaption>
    </figure>
  );
}
