import AppDemo from './AppDemo.jsx';
import DownloadButtons from './DownloadButtons.jsx';
import Icon from './Icons.jsx';
import { APP, myDownload } from '../data.js';

export default function Hero({ demo }) {
  const win = myDownload().os === 'windows'; // SmartScreen notu yalnızca Windows'tan gelenlere
  return (
    <header className="band hero" id="top">
      <div className="wrap hgrid">
        <div className="hmain">
          <h1>Discord'a ve engelli sitelere VPN'siz bağlan.</h1>
          <p className="lead">LocalDNS kendi bilgisayarında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok.</p>
          <DownloadButtons />
          <ul className="trust" aria-label="Sürüm ve güven bilgileri">
            {APP.version && <li><Icon name="check" size={15} /><b>v{APP.version}</b></li>}
            <li><Icon name="shield" size={15} />MIT lisansı</li>
            <li><Icon name="block" size={15} />Telemetri yok</li>
            {APP.github && <li><a href={APP.github}><Icon name="code" size={15} />Kaynak kodu</a></li>}
          </ul>
          {win && <div className="ssnote" role="note">
            <Icon name="info" size={18} />
            <div>
              <b>Windows uyarı verirse</b>
              <span>"Bilgisayarınızı korudu" ekranında <kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>'a bas. <a href="#smartscreen">Neden?</a></span>
            </div>
          </div>}
          <span className="meta">{APP.os} · {APP.apkOs} · Linux · macOS 11+</span>
        </div>
        <figure className="hstage">
          <AppDemo demo={demo} />
          <figcaption>Dene: bu pencere uygulama gibi çalışır, gerçek bağlantı yapmaz.</figcaption>
        </figure>
      </div>
    </header>
  );
}
