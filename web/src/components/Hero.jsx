import AppDemo from './AppDemo.jsx';
import ErrorBoundary from './ErrorBoundary.jsx';
import DownloadButtons from './DownloadButtons.jsx';
import Icon from './Icons.jsx';
import { APP, myDownload } from '../data.js';
import { t } from '../i18n.js';

export default function Hero({ demo }) {
  const win = myDownload().os === 'windows'; // SmartScreen notu yalnızca Windows'tan gelenlere
  return (
    <header className="band hero" id="top">
      <div className="wrap hgrid">
        <div className="hmain">
          <h1>{t("Discord'a ve engelli sitelere VPN'siz bağlan.", 'Open Discord and blocked sites without a VPN.')}</h1>
          <p className="lead">{t("LocalDNS kendi bilgisayarında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok.", "LocalDNS runs on your own computer: it finds addresses over encrypted DNS and sends the first packet of each connection in a form your provider's filter can't read. No servers, no accounts.")}</p>
          <DownloadButtons />
          <ul className="trust" aria-label={t('Sürüm ve güven bilgileri', 'Version and trust information')}>
            {APP.version && <li><a href="yenilikler.html" title={t('Bu sürümde neler var', "What's in this version")}><Icon name="check" size={15} /><b>v{APP.version}</b></a></li>}
            <li><Icon name="shield" size={15} />{t('MIT lisansı', 'MIT license')}</li>
            <li><Icon name="block" size={15} />{t('Telemetri yok', 'No telemetry')}</li>
            {APP.github && <li><a href={APP.github}><Icon name="code" size={15} />{t('Kaynak kodu', 'Source code')}</a></li>}
          </ul>
          {win && <div className="ssnote" role="note">
            <Icon name="info" size={18} />
            <div>
              <b>{t('Windows uyarı verirse', 'If Windows shows a warning')}</b>
              {t(<span>"Bilgisayarınızı korudu" ekranında <kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>'a bas. <a href="#smartscreen">Neden?</a></span>,
                <span>On the "Windows protected your PC" screen, click <kbd>More info</kbd> › <kbd>Run anyway</kbd>. <a href="#smartscreen">Why?</a></span>)}
            </div>
          </div>}
          <span className="meta">{APP.os} · {APP.apkOs} · Linux · macOS 11+</span>
        </div>
        <figure className="hstage">
          <ErrorBoundary><AppDemo demo={demo} /></ErrorBoundary>
          <figcaption>{t('Dene: bu pencere uygulama gibi çalışır, gerçek bağlantı yapmaz.', 'Try it: this window works like the app but makes no real connection.')}</figcaption>
        </figure>
      </div>
    </header>
  );
}
