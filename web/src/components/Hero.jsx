import Icon from './Icons.jsx';
import PacketScene from './PacketScene.jsx';
import { APP, myDownload } from '../data.js';

export default function Hero() {
  // cihaza uygun dosya öne çıkar; ikinci düğme Android'de Windows, diğerlerinde Android
  const d = myDownload();
  const main = d.file ? d : { href: APP.file, label: 'Windows için indir' };
  const alt = d.os === 'android' ? { href: APP.file, label: 'Windows', icon: 'pc' } : { href: APP.apk, label: 'Android', icon: 'phone' };
  return (
    <header className="band hero" id="top">
      <div className="wrap">
        <div className="htop">
          <h1>Discord'a ve engelli sitelere VPN'siz bağlan.</h1>
          <div className="hside">
            <p className="lead">LocalDNS kendi bilgisayarında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok.</p>
            <div className="dlrow">
              <a className="btn big" href={main.href} download><Icon name="down" />{main.label}</a>
              <a className="btn big ghost" href={alt.href} download><Icon name={alt.icon} />{alt.label}</a>
            </div>
            <span className="meta">Sürüm {APP.version} · {APP.os} · {APP.apkOs} · <a href={APP.linux} download>Linux (64 bit)</a></span>
          </div>
        </div>
        <PacketScene />
      </div>
    </header>
  );
}
