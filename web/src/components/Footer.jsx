import Icon from './Icons.jsx';
import { APP, NAV } from '../data.js';
import { t } from '../i18n.js';

export default function Footer({ base = '' }) {
  return (
    <footer className="foot">
      <div className="wrap footin">
        <a className="brand" href={`${base}#top`}><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span>LocalDNS</a>
        {NAV.map((n) => <a key={n.id} href={`${base}#${n.id}`}>{n.label}</a>)}
        {APP.github && <a href={APP.github}>GitHub</a>}
        {APP.discuss && <a href={APP.discuss}>{t('Soru sor', 'Ask a question')}</a>}
        {APP.issue && <a href={APP.issue}>{t('Sorun bildir', 'Report a problem')}</a>}
        <a href="yenilikler.html">{t('Yenilikler', "What's new")}</a>
        <a href="gizlilik.html">{t('Gizlilik', 'Privacy')}</a>
        <span>{t('Motor Go, pencere Rust + ', 'Engine in Go, window in Rust + ')}<a href="https://tauri.app">Tauri</a>{t(' ile yazıldı.', '.')}</span>
      </div>
    </footer>
  );
}
