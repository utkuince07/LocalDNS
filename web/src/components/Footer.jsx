import Icon from './Icons.jsx';
import { APP, NAV } from '../data.js';
import { t } from '../i18n.js';

export default function Footer({ base = '' }) {
  return (
    <footer className="foot">
      <div className="wrap">
        <div className="foot-grid">
          <div>
            <a className="brand" href={`${base}#top`}><span className="orb"><Icon name="node" size={15} strokeWidth={2.4} /></span>LocalDNS</a>
            <p>{t("Discord'a ve engelli sitelere VPN'siz bağlanmak için ücretsiz, açık kaynak uygulama.", 'A free, open source app to open Discord and blocked sites without a VPN.')}</p>
          </div>
          <div>
            <h4>{t('Site', 'Site')}</h4>
            <ul>{NAV.map((n) => <li key={n.id}><a href={`${base}#${n.id}`}>{n.label}</a></li>)}</ul>
          </div>
          <div>
            <h4>{t('Kaynaklar', 'Resources')}</h4>
            <ul>
              <li><a href="yenilikler.html">{t('Yenilikler', "What's new")}</a></li>
              {APP.github && <li><a href={APP.github}>GitHub</a></li>}
              {APP.github && <li><a href={`${APP.github}/releases`}>{t('Bütün sürümler', 'All releases')}</a></li>}
              <li><a href="gizlilik.html">{t('Gizlilik politikası', 'Privacy policy')}</a></li>
            </ul>
          </div>
          <div>
            <h4>{t('Yardım', 'Help')}</h4>
            <ul>
              <li><a href={`${base}#sss`}>{t('Sık sorulan sorular', 'FAQ')}</a></li>
              {APP.discuss && <li><a href={APP.discuss}>{t('Soru sor', 'Ask a question')}</a></li>}
              {APP.issue && <li><a href={APP.issue}>{t('Sorun bildir', 'Report a problem')}</a></li>}
            </ul>
          </div>
        </div>
        <div className="foot-bot">
          <span>{t('MIT lisansı · Çerez, analiz aracı ve reklam yok', 'MIT license · No cookies, analytics or ads')}</span>
          <span>{APP.version && `v${APP.version} · `}{t('Pencere için ', 'Window by ')}<a href="https://tauri.app">Tauri</a>{t(' kullanır', '')}</span>
        </div>
      </div>
    </footer>
  );
}
