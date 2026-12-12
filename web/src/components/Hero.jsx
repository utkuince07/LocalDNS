import Icon from './Icons.jsx';
import PacketScene from './PacketScene.jsx';
import { APP, myDownload } from '../data.js';

export default function Hero() {
  // cihaza uygun dosya öne çıkar, diğer iki sistem yanında
  const d = myDownload();
  const all = [
    { os: 'windows', href: APP.file, label: 'Windows', icon: 'pc' },
    { os: 'android', href: APP.apk, label: 'Android', icon: 'phone' },
    { os: 'linux', href: d.os === 'linux' ? d.href : APP.linux, label: 'Linux', icon: 'pc' },
    { os: 'mac', href: APP.mac, label: 'macOS', icon: 'pc' },
  ];
  const main = all.find((x) => x.os === d.os) || all[0];
  const alts = all.filter((x) => x !== main);
  return (
    <header className="band hero" id="top">
      <div className="wrap">
        <div className="htop">
          <h1>Discord'a ve engelli sitelere VPN'siz bağlan.</h1>
          <div className="hside">
            <p className="lead">LocalDNS kendi bilgisayarında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok.</p>
            <div className="dlrow">
              <a className="btn big" href={main.href} download><Icon name="down" />{main.label} için indir</a>
              {alts.map((a) => <a key={a.os} className="btn big ghost" href={a.href} download><Icon name={a.icon} />{a.label}</a>)}
            </div>
            <span className="meta">{APP.os} · {APP.apkOs} · Linux · macOS 11+</span>
          </div>
        </div>
        <PacketScene />
      </div>
    </header>
  );
}
