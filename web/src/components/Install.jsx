import { useEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import { t } from '../i18n.js';
import { APP, ANDROID_INSTALL, BREW_CMD, INSTALL, INSTALL_CMD, LINUX_INSTALL, MAC_INSTALL, REQS, myDownload } from '../data.js';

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
  <a className={`btn ${main ? 'btn-p' : 'btn-g'}`} href={href} download title={title}><Icon name="down" size={17} />{children}{hint && <small>{hint}</small>}</a>
);
const Req = ({ list }) => <ul className="ireq">{list.map((r) => <li key={r}><Icon name="check" size={15} />{r}</li>)}</ul>;

// Platform kartları: Windows ve Android doğrudan indirir; Linux ve macOS'ta komutla kurulum aşağıdaki panelde
const PLATFORMS = [
  { id: 'windows', name: 'Windows', icon: 'pc', req: t('Windows 10 ve 11 · x64 ve ARM64', 'Windows 10 and 11 · x64 and ARM64'),
    pts: [t('Kurulum dosyası, Başlat menüsü', 'Installer and Start menu entry'), t('Sistem tepsisinde çalışır', 'Runs in the system tray'), t('Kendini günceller', 'Updates itself')],
    href: APP.setup, btn: t('Windows için indir', 'Download for Windows'), fn: 'LocalDNS-Setup.exe' },
  { id: 'android', name: 'Android', icon: 'phone', req: t('Android 7.0 ve üstü · Android TV dahil', 'Android 7.0 and later · Android TV too'),
    pts: [t('Yerel VPN: trafik telefonda kalır', 'Local VPN: traffic stays on the phone'), t('Hızlı ayar kutucuğu', 'Quick settings tile'), t('Pil dostu', 'Battery friendly')],
    href: APP.apk, btn: t('Android için indir', 'Download for Android'), fn: 'LocalDNS.apk' },
  { id: 'linux', name: 'Linux', icon: 'pc', req: t('x86_64 ve arm64 · .deb · .rpm', 'x86_64 and arm64 · .deb · .rpm'),
    pts: [t('Tek komutla kurulum', 'One-command install'), t('Arayüz tarayıcıda açılır', 'Interface opens in your browser'), t('Tepsi simgesi', 'Tray icon')],
    btn: t('Kurulum komutu', 'Install command'), fn: 'sudo localdns' },
  { id: 'mac', name: 'macOS', icon: 'pc', req: t('macOS 11 ve üstü · Apple Silicon ve Intel', 'macOS 11 and later · Apple Silicon and Intel'),
    pts: [t('Tek komut ya da Homebrew', 'One command or Homebrew'), t('Arayüz tarayıcıda açılır', 'Interface opens in your browser'), t('Menü çubuğu simgesi', 'Menu bar icon')],
    btn: t('Kurulum komutu', 'Install command'), fn: 'brew install localdns' },
];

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
      <div className="ssw in" role="note">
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
    <div className="ipanel">
      <ol className="isteps card">{steps.map((s) => <li key={s.title}><h4>{s.title}</h4><p>{s.text}</p></li>)}</ol>
      <aside className="iside card">{side}</aside>
    </div>
  );
}

export default function Install() {
  // başka sayfadaki aramadan gelindiyse o platform seçili açılır
  const mine = myDownload().os;
  const [os, setOs] = useState(() => {
    let asked = null;
    try { asked = sessionStorage.getItem('ld.os'); sessionStorage.removeItem('ld.os'); } catch { /* gizli pencere */ }
    const want = asked || mine;
    return PLATFORMS.some((p) => p.id === want) ? want : 'windows';
  });
  const panelRef = useRef(null);
  // Açılıştaki düğmeler, menüdeki İndir ve arama buradaki platformu seçer
  useEffect(() => {
    const on = (e) => { if (PLATFORMS.some((p) => p.id === e.detail)) setOs(e.detail); };
    window.addEventListener('ld:os', on);
    return () => window.removeEventListener('ld:os', on);
  }, []);
  const choose = (id, scroll) => {
    setOs(id);
    if (scroll) requestAnimationFrame(() => panelRef.current?.scrollIntoView({ block: 'start' }));
  };
  const onKey = (e) => {
    const i = PLATFORMS.findIndex((p) => p.id === os);
    const n = e.key === 'ArrowRight' ? (i + 1) % 4 : e.key === 'ArrowLeft' ? (i + 3) % 4 : -1;
    if (n < 0) return;
    e.preventDefault();
    setOs(PLATFORMS[n].id);
    e.currentTarget.parentNode.querySelectorAll('[role=tab]')[n]?.focus();
  };
  return (
    <section className="sec" id="kurulum">
      <div className="container">
        <div className="sh rv">
          <span className="eyb"><b>05</b>{t('İndir ve kur', 'Download and install')}</span>
          <h2>{t('Bir dakikada', 'Set up in')}{' '}<span className="gt">{t('kur ve bağlan.', 'a minute.')}</span></h2>
          <p className="lead">{t('Hesap gerekmez, ücretsizdir. Düğmeler her zaman son sürümü indirir', 'No account needed, and it\'s free. The buttons always download the latest version')}{APP.version ? ` (v${APP.version}).` : '.'}</p>
        </div>
        <div className="plats rv" role="tablist" aria-label={t('Platform', 'Platform')}>
          {PLATFORMS.map((p) => (
            <div key={p.id} className="plat card rvi spot" role="tab" id={`ku-t-${p.id}`} aria-controls={`ku-p-${p.id}`} aria-selected={os === p.id}
              tabIndex={os === p.id ? 0 : -1} onClick={(e) => { if (!e.target.closest('a,button')) choose(p.id); }}
              onKeyDown={(e) => { if ((e.key === 'Enter' || e.key === ' ') && e.target === e.currentTarget) { e.preventDefault(); choose(p.id); } else onKey(e); }}>
              <span className="icn"><Icon name={p.icon} size={20} /></span>
              <h3>{p.name}{p.id === mine && <span className="yours">{t('bu cihaz', 'this device')}</span>}</h3>
              <p className="req">{p.req}</p>
              <ul>{p.pts.map((x) => <li key={x}><Icon name="check" size={15} />{x}</li>)}</ul>
              {p.href
                ? <a className={`btn ${os === p.id ? 'btn-p' : 'btn-g'}`} href={p.href} download onClick={() => setOs(p.id)}><Icon name="down" size={17} />{p.btn}</a>
                : <button className={`btn ${os === p.id ? 'btn-p' : 'btn-g'}`} onClick={() => choose(p.id, true)}><Icon name="code" size={17} />{p.btn}</button>}
              <span className="fn">{p.fn}</span>
            </div>
          ))}
        </div>
        <div role="tabpanel" id={`ku-p-${os}`} aria-labelledby={`ku-t-${os}`} ref={panelRef} key={os}>
          <Panel os={os} />
        </div>
      </div>
    </section>
  );
}
