import Icon from './Icons.jsx';
import PacketScene from './PacketScene.jsx';
import { APP } from '../data.js';

export default function Hero() {
  return (
    <header className="band hero" id="top">
      <div className="wrap">
        <div className="htop">
          <h1>Discord'a ve engelli sitelere VPN'siz bağlan.</h1>
          <div className="hside">
            <p className="lead">LocalDNS kendi bilgisayarında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok.</p>
            <div className="dlrow">
              <a className="btn big" href={APP.file} download><Icon name="down" />Windows için indir</a>
              <a className="btn big ghost" href={APP.apk} download><Icon name="phone" />Android</a>
            </div>
            <span className="meta">Sürüm {APP.version} · {APP.os} · {APP.apkOs} · <a href={APP.linux} download>Linux (64 bit)</a></span>
          </div>
        </div>
        <PacketScene />
      </div>
    </header>
  );
}
