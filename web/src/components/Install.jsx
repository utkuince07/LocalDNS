import { useEffect, useState } from 'react';
import Icon from './Icons.jsx';
import PTabs from './PTabs.jsx';
import { APP, ANDROID_INSTALL, BREW_CMD, INSTALL, INSTALL_CMD, LINUX_INSTALL, MAC_INSTALL, REQS, myDownload } from '../data.js';

const PLATFORMS = [
  { id: 'windows', label: 'Windows', icon: <Icon name="pc" size={18} /> },
  { id: 'android', label: 'Android', icon: <Icon name="phone" size={18} /> },
  { id: 'linux', label: 'Linux', icon: <Icon name="pc" size={18} /> },
  { id: 'mac', label: 'macOS', icon: <Icon name="pc" size={18} /> },
];

const Steps = ({ list }) => (
  <ol className="inst">
    {list.map((s, i) => <li key={s.title}><span className="num">{i + 1}</span><h3>{s.title}</h3><p>{s.text}</p></li>)}
  </ol>
);

function Panel({ os }) {
  if (os === 'android') return (
    <>
      <Steps list={ANDROID_INSTALL} />
      <div className="dlrow mt2"><a className="btn sm" href={APP.apk} download><Icon name="down" size={18} />LocalDNS.apk</a></div>
      <div className="req"><span><Icon name="check" size={18} />{APP.apkOs}</span><span><Icon name="check" size={18} />Telefon, tablet ve Android TV</span></div>
    </>
  );
  if (os === 'linux') return (
    <>
      <Steps list={LINUX_INSTALL} />
      <div className="code mt2"><pre>{INSTALL_CMD}</pre></div>
      <div className="dlrow mt2">
        <a className="btn sm" href={APP.linux} download><Icon name="down" size={18} />amd64</a>
        <a className="btn sm ghost" href={APP.linuxArm} download><Icon name="down" size={18} />arm64</a>
      </div>
      <div className="req"><span><Icon name="check" size={18} />64 bit Linux (x86_64 ya da arm64)</span><span><Icon name="check" size={18} />sudo</span></div>
    </>
  );
  if (os === 'mac') return (
    <>
      <Steps list={MAC_INSTALL} />
      <div className="code mt2"><pre>{INSTALL_CMD}</pre></div>
      <div className="code"><pre>{BREW_CMD}</pre></div>
      <div className="dlrow mt2">
        <a className="btn sm" href={APP.mac} download><Icon name="down" size={18} />Apple Silicon</a>
        <a className="btn sm ghost" href={APP.macIntel} download><Icon name="down" size={18} />Intel</a>
      </div>
      <div className="req"><span><Icon name="check" size={18} />macOS 11 ve üstü</span><span><Icon name="check" size={18} />Yönetici şifresi (sudo)</span></div>
    </>
  );
  return (
    <>
      <Steps list={INSTALL} />
      <div className="dlrow mt2">
        <a className="btn sm" href={APP.setup} download><Icon name="down" size={18} />Kurulum (x64)</a>
        <a className="btn sm ghost" href={APP.file} download><Icon name="down" size={18} />Zip, kurulumsuz</a>
        <a className="btn sm ghost" href={APP.setupArm} download title="Snapdragon işlemcili Windows dizüstüleri"><Icon name="down" size={18} />ARM64 kurulum</a>
        <a className="btn sm ghost" href={APP.fileArm} download title="Snapdragon işlemcili Windows dizüstüleri"><Icon name="down" size={18} />ARM64 zip</a>
      </div>
      <div className="req">{REQS.map((r) => <span key={r}><Icon name="check" size={18} />{r}</span>)}</div>
      <div className="ssnote" role="note">
        <Icon name="info" size={18} />
        <div>
          <b>Windows uyarı verirse</b>
          <span>"Bilgisayarınızı korudu" ekranında <kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>'a bas. Dosya henüz imzalı olmadığı için çıkar. <a href="#smartscreen">Ayrıntı</a></span>
        </div>
      </div>
    </>
  );
}

export default function Install() {
  const mine = myDownload().os;
  const [os, setOs] = useState(PLATFORMS.some((p) => p.id === mine) ? mine : 'windows');
  // Üstteki Linux/macOS düğmeleri ve menüdeki İndir buradaki sekmeyi seçer
  useEffect(() => {
    const on = (e) => { if (PLATFORMS.some((p) => p.id === e.detail)) setOs(e.detail); };
    window.addEventListener('ld:os', on);
    return () => window.removeEventListener('ld:os', on);
  }, []);
  return (
    <section className="band tint" id="kurulum">
      <div className="wrap">
        <h2>Bir dakikada hazır</h2>
        <p className="lead mt">Cihazını seç; hesap yok, Windows’ta kurulum isteğe bağlı.</p>
        <PTabs items={PLATFORMS} value={os} onChange={setOs} label="Platform" idPrefix="ku" />
        <div role="tabpanel" id={`ku-p-${os}`} aria-labelledby={`ku-t-${os}`} key={os} className="fgrid">
          <Panel os={os} />
        </div>
      </div>
    </section>
  );
}
