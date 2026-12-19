import Icon from './Icons.jsx';
import { APP, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// Son çağrı: cihazına uygun indirme ve öbür sistemler
export default function Final() {
  const d = myDownload();
  const all = [['windows', 'Windows', 'pc', APP.setup], ['android', 'Android', 'phone', APP.apk], ['linux', 'Linux', 'pc'], ['mac', 'macOS', 'pc']];
  return (
    <section className="final">
      <div className="container">
        <div className="finalbox glass">
          <h2>{t('Discord ve engelli siteler, bir dokunuş uzağında.', 'Discord and blocked sites, one tap away.')}</h2>
          <p className="lead">{t('Ücretsiz ve açık kaynak. Kurulumu bir dakika sürer, kesince her şey geri alınır.', 'Free and open source. Setup takes a minute, and disconnecting undoes everything.')}</p>
          <div className="cta-row">
            {d.file
              ? <a className="btn btn-primary btn-lg" href={d.href} download><Icon name="down" />{d.label}</a>
              : <a className="btn btn-primary btn-lg" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(); }}><Icon name="down" />{t('Kurulum', 'Install')}</a>}
          </div>
          <div className="platrow">
            {all.filter(([os]) => os !== d.os).map(([os, label, icon, href]) => (href
              ? <a key={os} className="btn btn-glass btn-sm" href={href} download><Icon name={icon} size={16} />{label}</a>
              : <a key={os} className="btn btn-glass btn-sm" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(os); }}><Icon name={icon} size={16} />{label}</a>))}
          </div>
        </div>
      </div>
    </section>
  );
}
