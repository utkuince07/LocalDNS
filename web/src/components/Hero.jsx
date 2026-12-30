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
    <>
      <header className="hero f-teal" id="top">
        <i className="spot" aria-hidden="true" />
        <div className="wrap hgrid">
          <div className="hmain">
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
          {/* kutu mozaiği: büyük kutuda denenebilen uygulama, yanında kısa bilgiler */}
          <div className="mosaic">
            <figure className="hstage">
              <ErrorBoundary><AppDemo demo={demo} /></ErrorBoundary>
              <figcaption>{t('Dene: bu pencere uygulama gibi çalışır, gerçek bağlantı yapmaz.', 'Try it: this window works like the app but makes no real connection.')}</figcaption>
            </figure>
            <ul className="trust" aria-label={t('Sürüm ve güven bilgileri', 'Version and trust information')}>
              <li><b>{t('Ücretsiz', 'Free')}</b><Icon name="shield" size={26} /></li>
              <li><b>{t('Veri toplamaz', 'Collects no data')}</b><Icon name="block" size={26} /></li>
              {APP.github && <li><a href={APP.github}><b>{t('Kaynak kodu', 'Source code')}</b><Icon name="code" size={26} /></a></li>}
              {APP.version && <li><a href="yenilikler.html" title={t('Bu sürümde neler var', "What's in this version")}><b>v{APP.version}</b><Icon name="arrow" size={26} /></a></li>}
            </ul>
          </div>
        </div>
      </header>
      <ul className="strip" aria-label={t('Çalıştığı yerler', 'Where it runs')}>
        {[['windows', 'Windows', APP.os.replace(/^Windows /, '')], ['android', 'Android', APP.apkOs.replace(/^Android /, '')], ['linux', 'Linux', 'x86_64, ARM'], ['mac', 'macOS', '11+']].map(([os, label, note]) => (
          <li key={os}><a href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(os); }}><OsIcon os={os} size={26} /><span><b>{label}</b><small>{note}</small></span><Icon name="down" size={18} /></a></li>
        ))}
      </ul>
      <nav className="band hsteps" aria-label={t('3 adımda kullan', 'Use it in 3 steps')}>
        <div className="wrap">
          <h2>{t('3 adımda kullan', 'Use it in 3 steps')}</h2>
          <ol>
            {QUICK.map((q) => (
              <li key={q.n} style={{ '--k': q.n }}>
                <a href={`#${q.to}`} onClick={(e) => { if (q.n !== 1) return; e.preventDefault(); goInstall(myDownload().os); }}>
                  <span className="hsn" aria-hidden="true">{q.n}</span>
                  <span className="hst"><b><Icon name={q.icon} size={20} />{q.title}</b><small>{q.text}</small></span>
                </a>
              </li>
            ))}
          </ol>
        </div>
      </nav>
    </>
  );
}
