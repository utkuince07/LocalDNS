import { useRef, useState } from 'react';
import { useLiquidIndicator } from '../liquidTab.js';
import Icon from './Icons.jsx';
import { t } from '../i18n.js';

// Hero görseli: bir HTTPS bağlantısının ilk paketi (ClientHello) sağlayıcının filtresinden geçerken.
// Kapalıyken filtre adı okur ve keser; açıkken paket filtrenin okuyamayacağı biçimde gider.
const VIEWS = {
  off: {
    read: 'discord.com', verdict: t('Engellendi', 'Blocked'), bad: true,
    cap: t("LocalDNS kapalı: filtre ClientHello'daki adı okuyor ve bağlantıyı kesiyor.", 'LocalDNS off: the filter reads the name in the ClientHello and cuts the connection.'),
  },
  record: {
    read: 'disc…', verdict: t('Ad eşleşmedi, geçti', 'No name match, passed'),
    cap: t('TLS kaydı bölme: ad iki kayda ayrılır, filtre yarım bir ad görür. Sunucu iki kaydı birleştirir.', 'TLS record split: the name is split across two records, so the filter sees half a name. The server joins the records.'),
  },
  oob: {
    read: '16 61 03…', verdict: t('TLS değil, geçti', 'Not TLS, passed'),
    cap: t('Acil veri: araya bir bayt girer. Filtre paketi tanıyamaz; sunucunun işletim sistemi o baytı atar.', "Urgent data: an extra byte is slipped in. The filter can't recognize the packet; the server's operating system drops that byte."),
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
  const segBox = useRef(null);
  const segInd = useRef(null);
  useLiquidIndicator(segBox, segInd, 'button.on', view);
  const v = VIEWS[view];
  const on = view !== 'off';
  return (
    <figure className="scene glass" aria-label={t('Paketin sağlayıcı filtresinden geçişi', "The packet passing the provider's filter")}>
      <div className="sbar">
        <span className="stitle">{t('Bir HTTPS bağlantısının ilk paketi', 'The first packet of an HTTPS connection')}</span>
        <div className="seg" role="radiogroup" aria-label={t('Gösterim', 'View')} ref={segBox}>
          <span className={`sind ${view === 'off' ? 'bad' : ''}`} ref={segInd} aria-hidden="true"><i /><b /></span>
          {[['off', t('LocalDNS kapalı', 'LocalDNS off')], ['record', t('TLS kaydı bölme', 'TLS record split')], ['oob', t('Acil veri', 'Urgent data')]].map(([id, label]) => (
            <button key={id} role="radio" aria-checked={view === id} className={`${id === 'off' ? 'bad ' : ''}${view === id ? 'on' : ''}`} onClick={() => setView(id)}>{label}</button>
          ))}
        </div>
      </div>
      <div className={`track ${on ? 'is-on' : 'is-off'}`}>
        <div className="rail" />
        <div className="st left"><span className="sic"><Icon name="pc" size={26} /></span><b>{t('Bilgisayarın', 'Your computer')}</b><small>{t('Discord, tarayıcı', 'Discord, browser')}</small></div>
        <div className="gate">
          <div className="wall" />
          <div className="beam" />
          <div className={`read ${v.bad ? 'bad' : ''}`} aria-live="polite">
            <small>{t('Sağlayıcının filtresi okuyor', "Provider's filter reads")}</small>
            <b>{v.read}</b>
            <span>{v.verdict}</span>
          </div>
        </div>
        <div className={`st right ${on ? 'lit' : ''}`}><span className="sic"><Icon name="server" size={26} /></span><b>discord.com</b><small>{on ? t('bağlantı kuruldu', 'connected') : t('ulaşılamıyor', 'unreachable')}</small></div>
        {[0, 1].map((i) => <Packet key={`${view}${i}`} view={view} i={i} />)}
      </div>
      <figcaption className="scap">{v.cap}</figcaption>
    </figure>
  );
}
