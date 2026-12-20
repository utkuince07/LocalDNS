import { useEffect, useState } from 'react';
import Icon from './Icons.jsx';
import PacketScene from './PacketScene.jsx';
import { t } from '../i18n.js';
import { APP, ANDROID_INSTALL, BREW_CMD, FAQ, INSTALL, INSTALL_CMD, LINUX_INSTALL, MAC_INSTALL, REQS, TRANSPARENCY, myDownload } from '../data.js';

const SECTIONS = [
  ['nasil', t('Nasıl çalışır', 'How it works')],
  ['seffaflik', t('Gizlilik', 'Privacy')],
  ['kurulum', t('Kurulum', 'Install')],
  ['sss', t('Sık sorulan sorular', 'FAQ')],
];

function Toc() {
  const [on, setOn] = useState('');
  useEffect(() => {
    const io = new IntersectionObserver((es) => es.forEach((e) => { if (e.isIntersecting) setOn(e.target.id); }), { rootMargin: '-30% 0px -60% 0px' });
    SECTIONS.forEach(([id]) => { const el = document.getElementById(id); if (el) io.observe(el); });
    return () => io.disconnect();
  }, []);
  return (
    <nav className="toc" aria-label={t('Bu bölümde', 'On this page')}>
      <span className="label">{t('Bu bölümde', 'On this page')}</span>
      {SECTIONS.map(([id, label]) => <a key={id} href={`#${id}`} className={on === id ? 'on' : ''}>{label}</a>)}
    </nav>
  );
}

function How() {
  return (
    <section className="dsec" id="nasil">
      <span className="label">01</span>
      <h2>{t('Engel iki yerde, LocalDNS ikisini de aşar', 'Blocking happens in two places; LocalDNS gets past both')}</h2>
      <p>{t("Sağlayıcılar önce DNS'te yanlış adres döndürür, sonra bağlantının ilk paketindeki site adını (SNI) okuyup bağlantıyı keser. LocalDNS ikisini de cihazının içinde çözer; arada başka bir sunucu yoktur.",
        'Providers first return a wrong address in DNS, then read the site name (SNI) in the first packet of the connection and cut it. LocalDNS handles both on your device; there is no server in between.')}</p>
      <PacketScene />
      <ol className="steps">
        <li><b>{t('Doğru adres', 'The right address')}</b><p>{t("Her ad hem sağlayıcının DNS'ine hem şifreli DNS'e (DoH) sorulur. Cevaplar farklıysa site engellidir ve gerçek adres kullanılır.", "Each name is looked up with both your provider's DNS and encrypted DNS (DoH). If the answers differ, the site is blocked and the real address is used.")}</p></li>
        <li><b>{t('Okunamayan ilk paket', 'An unreadable first packet')}</b><p>{t('İlk paket adın ortasından bölünür ya da araya filtreyi şaşırtan bir bayt girer. Sunucu paketi yine eksiksiz alır.', 'The first packet is split in the middle of the name, or an extra byte that confuses the filter is slipped in. The server still gets the whole packet.')}</p></li>
        <li><b>{t('En hızlı yöntem kazanır', 'The fastest method wins')}</b><p>{t('Yöntemler kademeli yarışır: biri kesilirse sıradaki hemen devreye girer; ilk cevap veren kazanır ve o site için hatırlanır.', 'Methods race in staggered order: when one is cut, the next takes over at once; the first to answer wins and is remembered for that site.')}</p></li>
      </ol>
    </section>
  );
}

function Privacy() {
  const tr = TRANSPARENCY;
  return (
    <section className="dsec" id="seffaflik">
      <span className="label">02</span>
      <h2>{t('Nereye bağlanır, neyi görür?', 'Where does it connect, and what does it see?')}</h2>
      <p>{t("Hesap, sunucu, reklam ya da kullanım istatistiği yok. LocalDNS'in internete çıktığı her yer aşağıda; hepsini ", 'No accounts, servers, ads or usage statistics. Every place LocalDNS connects to is below; you can check all of it in the ')}
        {APP.github ? <a href={APP.github}>{t('açık kaynak kodunda', 'open source code')}</a> : t('açık kaynak kodunda', 'open source code')}{t(' denetleyebilirsin.', '.')}</p>
      <div className="rows" role="list">
        {tr.goes.map((g) => (
          <div className="rowi" role="listitem" key={g.to}>
            <div><h4><Icon name={g.icon} size={17} />{g.to}</h4><small>{g.when}</small></div>
            <p>{g.what}</p>
          </div>
        ))}
      </div>
      <div className="cols">
        <div className="box no"><h4>{t('Hiç gönderilmeyenler', 'Never sent')}</h4><ul>{tr.never.map((n) => <li key={n}><Icon name="close" size={15} />{n}</li>)}</ul></div>
        <div className="box yes"><h4>{t('Yalnızca cihazında kalanlar', 'Stays only on your device')}</h4><ul>{tr.local.map((n) => <li key={n}><Icon name="check" size={15} />{n}</li>)}</ul>
          <p className="fine">{t("Hepsi LocalDNS'in kendi klasöründe durur; klasörü silince hepsi gider.", "All of it lives in LocalDNS's own folder; delete the folder and it's gone.")}</p></div>
      </div>
      <p className="fine" style={{ marginTop: 16 }}>{tr.site}</p>
    </section>
  );
}

const PLATFORMS = [['windows', 'Windows', 'pc'], ['android', 'Android', 'phone'], ['linux', 'Linux', 'pc'], ['mac', 'macOS', 'pc']];

function Code({ cmd }) {
  const [done, setDone] = useState(false);
  const copy = async () => {
    try { await navigator.clipboard.writeText(cmd); setDone(true); setTimeout(() => setDone(false), 1600); } catch { /* izin yok */ }
  };
  return (
    <div className="code">
      <pre>{cmd}</pre>
      <button className={`copy ${done ? 'done' : ''}`} onClick={copy} aria-label={done ? t('Kopyalandı', 'Copied') : t('Komutu kopyala', 'Copy command')} title={done ? t('Kopyalandı', 'Copied') : t('Kopyala', 'Copy')}>
        <Icon name={done ? 'check' : 'copy'} size={15} />
      </button>
    </div>
  );
}

const Dl = ({ href, main, children, hint, title }) => (
  <a className={`btn ${main ? 'btn-ink' : 'btn-soft'}`} href={href} download title={title}><Icon name="down" size={16} />{children}{hint && <small>{hint}</small>}</a>
);
const Req = ({ list }) => <ul className="req">{list.map((r) => <li key={r}><Icon name="check" size={15} />{r}</li>)}</ul>;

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
      <p className="note" role="note">
        <Icon name="info" size={16} />
        <span><b>{t('Windows uyarı verirse: ', 'If Windows warns you: ')}</b>
          {t(<><kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>. <a href="#smartscreen">Ayrıntı</a></>, <><kbd>More info</kbd> › <kbd>Run anyway</kbd>. <a href="#smartscreen">Details</a></>)}</span>
      </p>
    </>);
  }
  return (
    <div className="ipanel" role="tabpanel" id={`ku-p-${os}`} aria-labelledby={`ku-t-${os}`}>
      <ol className="steps" style={{ marginTop: 0 }}>{steps.map((s) => <li key={s.title}><b>{s.title}</b><p>{s.text}</p></li>)}</ol>
      <aside className="iside">{side}</aside>
    </div>
  );
}

function Install() {
  const mine = myDownload().os;
  const [os, setOs] = useState(PLATFORMS.some(([id]) => id === mine) ? mine : 'windows');
  useEffect(() => {
    const on = (e) => { if (PLATFORMS.some(([id]) => id === e.detail)) setOs(e.detail); };
    window.addEventListener('ld:os', on);
    return () => window.removeEventListener('ld:os', on);
  }, []);
  const onKey = (e) => {
    const i = PLATFORMS.findIndex(([id]) => id === os);
    const n = e.key === 'ArrowRight' ? (i + 1) % 4 : e.key === 'ArrowLeft' ? (i + 3) % 4 : -1;
    if (n < 0) return;
    e.preventDefault();
    setOs(PLATFORMS[n][0]);
    e.currentTarget.querySelectorAll('button')[n]?.focus();
  };
  return (
    <section className="dsec" id="kurulum">
      <span className="label">03</span>
      <h2>{t('Bir dakikada hazır', 'Ready in a minute')}</h2>
      <p>{t('Cihazını seç. Hesap gerekmez, ücretsizdir.', "Pick your device. No account needed, and it's free.")}</p>
      <div className="seg2" role="tablist" aria-label={t('Platform', 'Platform')} onKeyDown={onKey}>
        {PLATFORMS.map(([id, label, icon]) => (
          <button key={id} role="tab" id={`ku-t-${id}`} aria-controls={`ku-p-${id}`} aria-selected={os === id} tabIndex={os === id ? 0 : -1}
            className={`fchip ${os === id ? 'on' : ''}`} onClick={() => setOs(id)}><Icon name={icon} size={14} />{label}</button>
        ))}
      </div>
      <Panel os={os} key={os} />
    </section>
  );
}

function Faq() {
  const [open, setOpen] = useState(-1);
  useEffect(() => {
    const go = () => {
      const i = FAQ.findIndex((f) => f.id && `#${f.id}` === window.location.hash);
      if (i >= 0) setOpen(i);
    };
    go();
    window.addEventListener('hashchange', go);
    return () => window.removeEventListener('hashchange', go);
  }, []);
  return (
    <section className="dsec" id="sss">
      <span className="label">04</span>
      <h2>{t('Sık sorulan sorular', 'Frequently asked questions')}</h2>
      <div className="faq">
        {FAQ.map((f, i) => {
          const isOpen = open === i;
          return (
            <div className={`qa ${isOpen ? 'open' : ''}`} key={f.q} id={f.id}>
              <h3><button aria-expanded={isOpen} aria-controls={`faq-${i}`} id={`faqb-${i}`} onClick={() => setOpen(isOpen ? -1 : i)}>
                {f.q}<Icon name="plus" size={18} className="pm" /></button></h3>
              <div className="ans" id={`faq-${i}`} role="region" aria-labelledby={`faqb-${i}`}><div><p>{f.a}</p></div></div>
            </div>
          );
        })}
      </div>
      <div className="help">
        {APP.discuss && <a className="btn btn-soft" href={APP.discuss}><Icon name="chat" size={16} />{t('Soru sor', 'Ask a question')}</a>}
        {APP.issue && <a className="btn btn-soft" href={APP.issue}><Icon name="bug" size={16} />{t('Sorun bildir', 'Report a problem')}</a>}
      </div>
    </section>
  );
}

export default function Guide() {
  return (
    <div className="wrap">
      <div className="docs">
        <Toc />
        <div className="doc"><How /><Privacy /><Install /><Faq /></div>
      </div>
    </div>
  );
}
