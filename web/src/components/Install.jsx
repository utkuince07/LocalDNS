import { useEffect, useState } from 'react';
import Icon from './Icons.jsx';
import PTabs from './PTabs.jsx';
import { t } from '../i18n.js';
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
      <div className="req"><span><Icon name="check" size={18} />{APP.apkOs}</span><span><Icon name="check" size={18} />{t('Telefon, tablet ve Android TV', 'Phone, tablet and Android TV')}</span></div>
    </>
  );
  if (os === 'linux') return (
    <>
      <Steps list={LINUX_INSTALL} />
      <div className="code mt2"><pre>{INSTALL_CMD}</pre></div>
      <div className="dlrow mt2">
        <a className="btn sm" href={APP.linux} download><Icon name="down" size={18} />amd64</a>
        <a className="btn sm ghost" href={APP.linuxArm} download><Icon name="down" size={18} />arm64</a>
        <a className="btn sm ghost" href={APP.deb} download><Icon name="down" size={18} />.deb</a>
        <a className="btn sm ghost" href={APP.rpm} download><Icon name="down" size={18} />.rpm</a>
      </div>
      <div className="req"><span><Icon name="check" size={18} />{t('64 bit Linux (x86_64 ya da arm64)', '64-bit Linux (x86_64 or arm64)')}</span><span><Icon name="check" size={18} />sudo</span></div>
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
      <div className="req"><span><Icon name="check" size={18} />{t('macOS 11 ve üstü', 'macOS 11 or later')}</span><span><Icon name="check" size={18} />{t('Yönetici şifresi (sudo)', 'Administrator password (sudo)')}</span></div>
    </>
  );
  return (
    <>
      <Steps list={INSTALL} />
      <div className="dlrow mt2">
        <a className="btn sm" href={APP.setup} download><Icon name="down" size={18} />{t('Kurulum (x64)', 'Installer (x64)')}</a>
        <a className="btn sm ghost" href={APP.setupArm} download title={t('Snapdragon işlemcili Windows dizüstüleri', 'Windows laptops with Snapdragon chips')}><Icon name="down" size={18} />{t('ARM64 kurulum', 'ARM64 installer')}</a>
      </div>
      <div className="req">{REQS.map((r) => <span key={r}><Icon name="check" size={18} />{r}</span>)}</div>
      <div className="ssnote" role="note">
        <Icon name="info" size={18} />
        <div>
          <b>{t('Windows uyarı verirse', 'If Windows shows a warning')}</b>
          {t(<span>"Bilgisayarınızı korudu" ekranında <kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>'a bas. Dosya henüz imzalı olmadığı için çıkar. <a href="#smartscreen">Ayrıntı</a></span>,
            <span>On the "Windows protected your PC" screen, click <kbd>More info</kbd> › <kbd>Run anyway</kbd>. It appears because the file isn't signed yet. <a href="#smartscreen">Details</a></span>)}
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
        <h2>{t('Bir dakikada hazır', 'Ready in a minute')}</h2>
        <p className="lead mt">{t('Cihazını seç; hesap gerekmez.', 'Pick your device; no account needed.')}</p>
        <PTabs items={PLATFORMS} value={os} onChange={setOs} label={t('Platform', 'Platform')} idPrefix="ku" />
        <div role="tabpanel" id={`ku-p-${os}`} aria-labelledby={`ku-t-${os}`} key={os} className="fgrid">
          <Panel os={os} />
        </div>
      </div>
    </section>
  );
}
