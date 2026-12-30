import { APP, NAV } from '../data.js';
import { t } from '../i18n.js';

// Alt bilgi: tek cümle, iki bağlantı sütunu ve sayfayı kapatan kocaman ad
export default function Footer({ base = '' }) {
  const links = [
    ['yenilikler.html', t('Yenilikler', "What's new")],
    APP.github && [APP.github, 'GitHub'],
    APP.discuss && [APP.discuss, t('Soru sor', 'Ask a question')],
    APP.issue && [APP.issue, t('Sorun bildir', 'Report a problem')],
    ['gizlilik.html', t('Gizlilik', 'Privacy')],
  ].filter(Boolean);
  return (
    <footer className="foot pad f-ink">
      <div className="wrap">
        <div className="footin">
          <div>
            <p>{t("Discord'a ve engelli sitelere VPN'siz bağlan. Ücretsiz ve açık kaynak.", 'Open Discord and blocked sites without a VPN. Free and open source.')}</p>
            <small>{t('Motor Go, pencere Rust + ', 'Engine in Go, window in Rust + ')}<a href="https://tauri.app">Tauri</a>{t(' ile yazıldı.', '.')}</small>
          </div>
          <ul>{NAV.map((n) => <li key={n.id}><a href={`${base}#${n.id}`}>{n.label}</a></li>)}</ul>
          <ul>{links.map(([href, label]) => <li key={href}><a href={href}>{label}</a></li>)}</ul>
        </div>
        <a className="fmark" href={`${base}#top`} aria-label={t('LocalDNS, sayfanın başı', 'LocalDNS, top of page')}>LocalDNS</a>
      </div>
    </footer>
  );
}
