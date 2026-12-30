import { useState, useRef } from 'react';
import Icon from './Icons.jsx';
import { t } from '../i18n.js';
import { useLiquidIndicator } from '../liquidTab.js';

// Hero görseli: bir HTTPS bağlantısının ilk paketi (ClientHello) sağlayıcının filtresinden geçerken.
// Kapalıyken filtre adı okur ve keser; açıkken paket filtrenin okuyamayacağı biçimde gider.
const VIEWS = {
  off: {
    read: 'discord.com', verdict: t('Engellendi', 'Blocked'), bad: true,
    cap: t('LocalDNS kapalı: filtre mesajdaki site adını okuyor ve bağlantıyı kesiyor.', "LocalDNS off: the filter reads the site's name in the message and cuts the connection."),
  },
  record: {
    read: 'disc…', verdict: t('Ad tanınmadı, geçti', 'Name not recognized, passed'),
    cap: t('Adı bölme: site adı iki parçaya ayrılır, filtre yalnızca yarısını görür. Site iki parçayı birleştirir.', "Split the name: the site's name is cut in two, so the filter only sees half. The site puts the pieces back together."),
  },
  oob: {
    read: '16 61 03…', verdict: t('Tanınmadı, geçti', 'Not recognized, passed'),
    cap: t('Ek harf: mesajın başına fazladan bir harf girer. Filtre mesajı tanıyamaz; site o harfi atıp gerisini okur.', "Extra letter: one extra letter is slipped in at the start. The filter can't recognize the message; the site drops that letter and reads the rest."),
  },
};

function Packet({ view, i }) {
  const style = { '--d': `${i * -2.25}s` };
  const cls = `pkt p${i}`;
  if (view === 'off') {
    return <div className={`${cls} stop`} style={style} aria-hidden="true"><span className="c">{t('ad', 'name')}: discord.com</span></div>;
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
  const segRef = useRef(null);
  const dropRef = useRef(null);
  useLiquidIndicator(segRef, dropRef, 'button.on', view);
  const on = view !== 'off';
  return (
    <figure className="scene c-pine" aria-label={t('Mesajın sağlayıcının filtresinden geçişi', "The message passing the provider's filter")}>
      <div className="sbar">
        <span className="stitle">{t('Bir bağlantının ilk mesajı', 'The first message of a connection')}</span>
        <div className={`sseg lqg v-${view}`} role="radiogroup" aria-label={t('Gösterim', 'View')} ref={segRef}>
          <span className="lqd" aria-hidden="true" ref={dropRef}><i /><b /></span>
          {[['off', t('LocalDNS kapalı', 'LocalDNS off')], ['record', t('Adı bölme', 'Split the name')], ['oob', t('Ek harf', 'Extra letter')]].map(([id, label]) => (
            <button key={id} role="radio" aria-checked={view === id} className={view === id ? 'on' : ''} onClick={() => setView(id)}>{label}</button>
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
