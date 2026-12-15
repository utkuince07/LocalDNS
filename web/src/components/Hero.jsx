import AppDemo from './AppDemo.jsx';
import DownloadButtons from './DownloadButtons.jsx';
import Icon from './Icons.jsx';
import { APP, myDownload } from '../data.js';

// Sürüm tarihi: "14 Aralık 2026"
function relDate() {
  if (!APP.released) return '';
  const d = new Date(APP.released);
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString('tr-TR', { day: 'numeric', month: 'long', year: 'numeric' });
}

export default function Hero({ demo }) {
  const date = relDate();
  const win = myDownload().os === 'windows'; // SmartScreen notu yalnızca Windows'tan gelenlere
  return (
    <header className="band hero" id="top">
      <div className="wrap hgrid">
        <div className="hmain">
          <h1>Discord'a ve engelli sitelere VPN'siz bağlan.</h1>
          <p className="lead">LocalDNS kendi bilgisayarında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok.</p>
          <DownloadButtons />
          <ul className="trust" aria-label="Sürüm ve güven bilgileri">
            {APP.version && <li><b>v{APP.version}</b>{date && <span> · {date}</span>}</li>}
            <li><Icon name="code" size={16} />Açık kaynak (MIT)</li>
            <li><Icon name="block" size={16} />Telemetri yok</li>
            {APP.github && <li><a href={APP.github}>GitHub'da kaynak kodu</a></li>}
          </ul>
          {win && <p className="ssnote">
            <Icon name="info" size={18} />
            <span>Windows "bilgisayarınızı korudu" derse <b>Ek bilgi › Yine de çalıştır</b>'a bas. <a href="#smartscreen">Neden?</a></span>
          </p>}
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
