import AppDemo from './AppDemo.jsx';
import ErrorBoundary from './ErrorBoundary.jsx';
import DownloadButtons from './DownloadButtons.jsx';
import Icon from './Icons.jsx';
import OsIcon from './OsIcon.jsx';
import SplitTitle from './SplitTitle.jsx';
import { APP, QUICK, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

export default function Hero({ demo }) {
  const win = myDownload().os === 'windows'; // SmartScreen notu yalnızca Windows'tan gelenlere
  return (
    <header className="band hero" id="top">
      <i className="spot" aria-hidden="true" />
      <div className="wrap hmain">
        <SplitTitle text={t("Discord'a ve engelli sitelere VPN'siz bağlan.", 'Open Discord and blocked sites without a VPN.')} />
        <p className="lead">{t('LocalDNS kendi cihazında çalışır ve internet sağlayıcının koyduğu engeli aşar. Araya kimsenin sunucusu girmez, hesap açman gerekmez.', "LocalDNS runs on your own device and gets around the block your internet provider puts in place. No one else's server in between, no account needed.")}</p>
        <DownloadButtons />
        {win && <div className="ssnote" role="note">
          <Icon name="info" size={18} />
          <div>
            <b>{t('Windows uyarı verirse', 'If Windows shows a warning')}</b>
            {t(<span>"Bilgisayarınızı korudu" ekranında <kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>'a bas. <a href="#smartscreen">Neden?</a></span>,
              <span>On the "Windows protected your PC" screen, click <kbd>More info</kbd> › <kbd>Run anyway</kbd>. <a href="#smartscreen">Why?</a></span>)}
          </div>
        </div>}
      </div>
      {/* pano: ortada denenebilen uygulama, iki yanında onu anlatan kartlar */}
      <div className="wrap board">
        <nav className="hsteps tile c-butter" aria-label={t('3 adımda kullan', 'Use it in 3 steps')}>
          <span className="tlb">{t('3 adımda kullan', 'Use it in 3 steps')}</span>
          <ol>
            {QUICK.map((q) => (
              <li key={q.n} style={{ '--k': q.n }}>
                <a href={`#${q.to}`} onClick={(e) => { if (q.n !== 1) return; e.preventDefault(); goInstall(myDownload().os); }}>
                  <span className="hsn" aria-hidden="true"><Icon name={q.icon} size={22} /></span>
                  <span className="hst"><b>{q.title}</b><small>{q.text}</small></span>
                </a>
              </li>
            ))}
          </ol>
        </nav>
        <figure className="hstage tile c-stage">
          <ErrorBoundary><AppDemo demo={demo} /></ErrorBoundary>
          <figcaption>{t('Dene: bu pencere uygulama gibi çalışır, gerçek bağlantı yapmaz.', 'Try it: this window works like the app but makes no real connection.')}</figcaption>
        </figure>
        <div className="hside">
          <ul className="trust tile c-wine" aria-label={t('Sürüm ve güven bilgileri', 'Version and trust information')}>
            <li><Icon name="shield" size={24} />{t('Ücretsiz', 'Free')}</li>
            <li><Icon name="block" size={24} />{t('Veri toplamaz', 'Collects no data')}</li>
            {APP.github && <li><a href={APP.github}><Icon name="code" size={24} />{t('Kaynak kodu', 'Source code')}</a></li>}
            {APP.version && <li><a href="yenilikler.html" title={t('Bu sürümde neler var', "What's in this version")}><Icon name="check" size={24} />v{APP.version}</a></li>}
          </ul>
          <div className="plats tile c-pink">
            <span className="tlb">{t('Çalıştığı yerler', 'Where it runs')}</span>
            <ul>{[['windows', APP.os], ['android', APP.apkOs], ['linux', 'Linux'], ['mac', 'macOS 11+']].map(([os, label]) => <li key={os}><OsIcon os={os} size={20} />{label}</li>)}</ul>
          </div>
        </div>
      </div>
    </header>
  );
}
