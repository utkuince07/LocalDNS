import PacketScene from './PacketScene.jsx';
import DownloadButtons from './DownloadButtons.jsx';
import { APP } from '../data.js';

export default function Hero() {
  return (
    <header className="band hero" id="top">
      <div className="wrap">
        <div className="htop">
          <h1>Discord'a ve engelli sitelere VPN'siz bağlan.</h1>
          <div className="hside">
            <p className="lead">LocalDNS kendi bilgisayarında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok.</p>
            <DownloadButtons />
            <span className="meta">{APP.os} · {APP.apkOs} · Linux · macOS 11+</span>
          </div>
        </div>
        <PacketScene />
      </div>
    </header>
  );
}
