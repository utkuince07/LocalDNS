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

function Code({ cmd }) {
  const [done, setDone] = useState(false);
  const copy = async () => {
    try { await navigator.clipboard.writeText(cmd); setDone(true); setTimeout(() => setDone(false), 1600); } catch { /* izin yok */ }
  };
  return (
    <div className="code">
      <pre>{cmd}</pre>
      <button className={`copy ${done ? 'done' : ''}`} onClick={copy} aria-label={done ? t('Kopyalandı', 'Copied') : t('Komutu kopyala', 'Copy command')} title={done ? t('Kopyalandı', 'Copied') : t('Kopyala', 'Copy')}>
        <Icon name={done ? 'check' : 'copy'} size={16} />
      </button>
    </div>
  );
}

const Dl = ({ href, main, children, hint, title }) => (
  <a className={`btn ${main ? 'btn-primary' : 'btn-glass'}`} href={href} download title={title}><Icon name="down" size={18} />{children}{hint && <small>{hint}</small>}</a>
);

const Req = ({ list }) => <ul className="req">{list.map((r) => <li key={r}><Icon name="check" size={16} />{r}</li>)}</ul>;

function Panel({ os }) {
  let steps; let side;
  if (os === 'android') {
    steps = ANDROID_INSTALL;
    side = (<>
      <h4>{t('İndir', 'Download')}</h4>
      <div className="dls"><Dl href={APP.apk} main hint="APK">LocalDNS.apk</Dl></div>
      <h4>{t('Gerekenler', 'Requirements')}</h4>
      <Req list={[APP.apkOs, t('Telefon, tablet ve Android TV', 'Phone, tablet and Android TV')]} />
    </>);
  } else if (os === 'linux') {
    steps = LINUX_INSTALL;
    side = (<>
      <h4>{t('Tek komutla kur', 'Install with one command')}</h4>
      <Code cmd={INSTALL_CMD} />
      <h4>{t('Ya da dosyayı indir', 'Or download a file')}</h4>
      <div className="dls">
        <Dl href={APP.deb} main hint="Ubuntu / Debian">.deb</Dl>
        <Dl href={APP.rpm} hint="Fedora">.rpm</Dl>
        <Dl href={APP.linux} hint="x86_64">tar.gz</Dl>
        <Dl href={APP.linuxArm} hint="arm64">tar.gz</Dl>
      </div>
      <h4>{t('Gerekenler', 'Requirements')}</h4>
      <Req list={[t('64 bit Linux (x86_64 ya da arm64)', '64-bit Linux (x86_64 or arm64)'), 'sudo']} />
    </>);
  } else if (os === 'mac') {
    steps = MAC_INSTALL;
    side = (<>
      <h4>{t('Tek komutla kur', 'Install with one command')}</h4>
      <div className="codes"><Code cmd={INSTALL_CMD} /><Code cmd={BREW_CMD} /></div>
      <h4>{t('Ya da dosyayı indir', 'Or download a file')}</h4>
      <div className="dls">
        <Dl href={APP.mac} main hint="arm64">Apple Silicon</Dl>
        <Dl href={APP.macIntel} hint="x86_64">Intel</Dl>
      </div>
      <h4>{t('Gerekenler', 'Requirements')}</h4>
      <Req list={[t('macOS 11 ve üstü', 'macOS 11 or later'), t('Yönetici şifresi (sudo)', 'Administrator password (sudo)')]} />
    </>);
  } else {
    steps = INSTALL;
    side = (<>
      <h4>{t('İndir', 'Download')}</h4>
      <div className="dls">
        <Dl href={APP.setup} main hint="x64">{t('Kurulum dosyası', 'Installer')}</Dl>
        <Dl href={APP.setupArm} hint="ARM64" title={t('Snapdragon işlemcili Windows dizüstüleri', 'Windows laptops with Snapdragon chips')}>{t('Snapdragon dizüstüler', 'Snapdragon laptops')}</Dl>
      </div>
      <h4>{t('Gerekenler', 'Requirements')}</h4>
      <Req list={REQS} />
      <div className="ssnote" role="note">
        <Icon name="info" size={17} />
        <span>
          <b>{t('Windows uyarı verirse: ', 'If Windows warns you: ')}</b>
          {t(<><kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>. Dosya henüz imzalı olmadığı için çıkar. <a href="#smartscreen">Ayrıntı</a></>,
            <><kbd>More info</kbd> › <kbd>Run anyway</kbd>. It appears because the file isn't signed yet. <a href="#smartscreen">Details</a></>)}
        </span>
      </div>
    </>);
  }
  return (
    <div className="install fgrid">
      <ol className="isteps glass">{steps.map((s) => <li key={s.title}><h4>{s.title}</h4><p>{s.text}</p></li>)}</ol>
      <aside className="iside glass">{side}</aside>
    </div>
  );
}

export default function Install() {
  // başka sayfadaki aramadan gelindiyse o platform seçili açılır
  let asked = null;
  try { asked = sessionStorage.getItem('ld.os'); sessionStorage.removeItem('ld.os'); } catch { /* gizli pencere */ }
  const mine = asked || myDownload().os;
  const [os, setOs] = useState(PLATFORMS.some((p) => p.id === mine) ? mine : 'windows');
  // Üstteki düğmeler ve menüdeki İndir buradaki sekmeyi seçer
  useEffect(() => {
    const on = (e) => { if (PLATFORMS.some((p) => p.id === e.detail)) setOs(e.detail); };
    window.addEventListener('ld:os', on);
    return () => window.removeEventListener('ld:os', on);
  }, []);
  return (
    <section className="section" id="kurulum">
      <div className="container">
        <div className="head center">
          <span className="eyebrow">{t('Kurulum', 'Install')}</span>
          <h2>{t('Bir dakikada hazır.', 'Ready in a minute.')}</h2>
          <p className="lead">{t('Cihazını seç. Hesap gerekmez, ücretsizdir.', "Pick your device. No account needed, and it's free.")}</p>
        </div>
        <div className="tabs-center">
          <PTabs items={PLATFORMS} value={os} onChange={setOs} label={t('Platform', 'Platform')} idPrefix="ku" />
        </div>
        <div role="tabpanel" id={`ku-p-${os}`} aria-labelledby={`ku-t-${os}`} key={os}>
          <Panel os={os} />
        </div>
      </div>
    </section>
  );
}
