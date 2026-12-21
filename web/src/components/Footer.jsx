import Icon from './Icons.jsx';
import { GitHubMark, Mark } from './Nav.jsx';
import { APP, NAV, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// Sayfanın sonundaki çağrı
export function Cta() {
  const d = myDownload();
  return (
    <section className="sec" aria-labelledby="cta-h">
      <div className="container">
        <div className="cta rvs">
          <h2 id="cta-h">{t('İndir, bağlan,', 'Download, connect,')}{' '}<span className="gt">{t('unut.', 'forget about it.')}</span></h2>
          <p>{t('Ücretsiz indir, bağlan ve Discord\'u yeniden aç. Hesap yok, sunucu yok.', 'Download it free, connect and reopen Discord. No account, no servers.')}</p>
          <div className="row">
            {d.file
              ? <a className="btn btn-p btn-lg" href={d.href} download><Icon name="down" size={19} />{d.label}</a>
              : <a className="btn btn-p btn-lg" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(); }}><Icon name="down" size={19} />{t('Kurulum', 'Install')}</a>}
            {APP.github && <a className="btn btn-g btn-lg" href={APP.github}><GitHubMark />{t("GitHub'da gör", 'View on GitHub')}</a>}
          </div>
        </div>
      </div>
    </section>
  );
}

export default function Footer({ base = '' }) {
  return (
    <footer className="foot">
      <div className="container">
        <div className="fgrid">
          <div className="fbrand">
            <a className="brand" href={`${base}#top`}><Mark />LocalDNS</a>
            <p>{t("Discord'a ve engelli sitelere VPN'siz bağlanmak için ücretsiz, açık kaynak uygulama.", 'A free, open source app to open Discord and blocked sites without a VPN.')}</p>
            {APP.version && <a className="ver" href="yenilikler.html">v{APP.version}</a>}
          </div>
          <div>
            <h4>{t('Ürün', 'Product')}</h4>
            <ul>
              {NAV.map((n) => <li key={n.id}><a href={`${base}#${n.id}`}>{n.label}</a></li>)}
              <li><a href={`${base}#kurulum`}>{t('İndir', 'Download')}</a></li>
            </ul>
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
        <div className="fbot">
          <span>{t('MIT lisansı · Çerez, analiz aracı ve reklam yok', 'MIT license · No cookies, analytics or ads')}</span>
          <span>{t('Pencere için ', 'Window by ')}<a href="https://tauri.app">Tauri</a>{t(' kullanır.', '.')}</span>
        </div>
      </div>
    </footer>
  );
}
