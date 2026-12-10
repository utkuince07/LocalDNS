import Icon from './Icons.jsx';
import AppDemo from './AppDemo.jsx';
import TrayMenu from './TrayMenu.jsx';
import { APP } from '../data.js';

export default function Hero({ demo }) {
  return (
    <header className="band hero" id="top">
      <div className="wrap">
        <div className="top">
          <div>
            <h1>Discord'a sesli bağlan, sistemin aynı kalsın.</h1>
            <p className="lead">LocalDNS yalnızca Discord'un ve seçtiğin oyunların adreslerini güvenli DNS'ten çözer, engeli aşar ve uygulamadaki ses bağlantısını düzeltir. Bilgisayarının geri kalanı her zamanki gibi çalışır.</p>
          </div>
          <div className="dl">
            <div className="dlrow">
              <a className="btn big" href={APP.file} download><Icon name="down" />Windows için indir</a>
              <a className="btn big ghost" href={APP.apk} download><Icon name="phone" />Android</a>
            </div>
            <span className="meta">Sürüm {APP.version} · {APP.os} · {APP.apkOs}</span>
          </div>
        </div>
        <div className="stage">
          <div className="demo">
            <AppDemo demo={demo} />
          </div>
          <div className="side">
            <p className="hint"><span className="dot" />Canlı demo: güç düğmesine, modlara ve sekmelere tıkla. Gerçek bağlantı yapmaz.</p>
            <TrayMenu demo={demo} />
          </div>
        </div>
      </div>
    </header>
  );
}
