import DownloadButtons from './DownloadButtons.jsx';
import Icon from './Icons.jsx';
import { APP, NAV } from '../data.js';
import { t } from '../i18n.js';

// Alt bilgi: son çağrı (ana sayfada indirme düğmeleri) ve bağlantılar, tek renkli büyük bir kartta
export default function Footer({ base = '' }) {
  const links = [
    ['yenilikler.html', t('Yenilikler', "What's new")],
    APP.github && [APP.github, 'GitHub'],
    APP.discuss && [APP.discuss, t('Soru sor', 'Ask a question')],
    APP.issue && [APP.issue, t('Sorun bildir', 'Report a problem')],
    ['gizlilik.html', t('Gizlilik', 'Privacy')],
  ].filter(Boolean);
  return (
    <footer className="foot pad sheet c-lilac">
      <div className="wrap">
        <div className="fcta">
          <p>{t("Discord'a ve engelli sitelere VPN'siz bağlan. Ücretsiz ve açık kaynak.", 'Open Discord and blocked sites without a VPN. Free and open source.')}</p>
          {base ? <a className="btn big" href={`${base}#kurulum`}>{t('İndir', 'Download')}</a> : <DownloadButtons />}
        </div>
        <div className="footin">
          <div>
            <a className="brand" href={`${base}#top`}><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span>LocalDNS</a>
            <small>{t('Motor Go, pencere Rust + ', 'Engine in Go, window in Rust + ')}<a href="https://tauri.app">Tauri</a>{t(' ile yazıldı.', '.')}</small>
          </div>
          <ul>{NAV.map((n) => <li key={n.id}><a href={`${base}#${n.id}`}>{n.label}</a></li>)}</ul>
          <ul>{links.map(([href, label]) => <li key={href}><a href={href}>{label}</a></li>)}</ul>
        </div>
      </div>
    </footer>
  );
}
