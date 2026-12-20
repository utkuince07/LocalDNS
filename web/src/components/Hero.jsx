import AppDemo from './AppDemo.jsx';
import Icon from './Icons.jsx';
import { DNS_LIST } from '../useAppDemo.js';
import { APP, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';
import { useEffect, useRef, useState } from 'react';

// Açılıştaki kayan satır: engelli adresin şifreli DNS ile açıldığını gösterir (örnek adresler)
const TICK = ['discord.com', 'gateway.discord.gg', 'cdn.discordapp.com', 'media.discordapp.net', 'discord.gg'];
function Ticker() {
  const [i, setI] = useState(0);
  const ref = useRef(null);
  // yalnızca ekranda görünürken ve sekme açıkken döner: boşta hiçbir şey çizilmez
  useEffect(() => {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return undefined;
    let id = 0;
    let seen = true;
    const run = () => {
      const want = seen && !document.hidden;
      if (want && !id) id = setInterval(() => setI((n) => (n + 1) % TICK.length), 2400);
      else if (!want && id) { clearInterval(id); id = 0; }
    };
    const io = new IntersectionObserver(([e]) => { seen = e.isIntersecting; run(); });
    if (ref.current) io.observe(ref.current);
    document.addEventListener('visibilitychange', run);
    run();
    return () => { clearInterval(id); io.disconnect(); document.removeEventListener('visibilitychange', run); };
  }, []);
  return (
    <div className="ticker" aria-hidden="true" ref={ref}>
      <span className="tk-d" key={i}>{TICK[i]}</span>
      <span className="tk-x"><Icon name="close" size={14} />{t('sağlayıcı DNS', 'provider DNS')}</span>
      <span className="tk-a">→</span>
      <span className="tk-o"><Icon name="check" size={14} />{t('LocalDNS ile açık', 'open with LocalDNS')}</span>
    </div>
  );
}

// Pencerenin çevresindeki durum kartları: demo penceresiyle aynı durumu gösterir (bağlanınca canlanır)
function Chips({ demo }) {
  const on = demo.state === 'açık';
  const dns = DNS_LIST.filter(([k]) => demo.dns.includes(k)).map(([, n]) => n).join(' + ');
  const chips = [
    { cls: 'c1', icon: 'head', k: 'Discord', v: on ? (demo.voice ? t('Ses doğrudan bağlı', 'Voice connected directly') : t('Açıldı', 'Open')) : t('Engelli', 'Blocked'), state: on ? 'on' : 'warn' },
    { cls: 'c2', icon: 'lock', k: 'DNS', v: on ? `${dns} · DoH` : t("Sağlayıcının DNS'i", "Provider's DNS"), state: on ? 'on' : 'off' },
    { cls: 'c3', icon: 'globe', k: t('Engelli siteler', 'Blocked sites'), v: on ? t(`${demo.tunnels} site tünelden açıldı`, `${demo.tunnels} opened via tunnel`) : t('Açılmıyor', "Won't open"), state: on ? 'on' : 'warn' },
    { cls: 'c4', icon: 'block', k: t('Reklam engeli', 'Ad blocker'), v: !demo.ad ? t('Kapalı', 'Off') : on ? t(`${demo.adCount} reklam engellendi`, `${demo.adCount} ads blocked`) : t('Bağlanınca çalışır', 'Works once connected'), state: on && demo.ad ? 'on' : 'off' },
  ];
  return chips.map((c) => (
    <div key={c.cls} className={`hchip glass ${c.cls} ${c.state}`} aria-hidden="true">
      <span className="ci"><Icon name={c.icon} size={19} /></span>
      <span><small>{c.k}</small><b>{c.v}</b></span>
    </div>
  ));
}

export default function Hero({ demo }) {
  const d = myDownload();
  const win = d.os === 'windows';
  const others = [['windows', 'Windows', APP.setup], ['android', 'Android', APP.apk], ['linux', 'Linux'], ['mac', 'macOS']].filter(([os]) => os !== d.os);
  return (
    <header className="hero" id="top">
      <div className="container hero-grid">
        <div className="hero-copy">
        {APP.version && (
          <a className="pill glass" href="yenilikler.html">
            <b>v{APP.version}</b>{t('Yeni sürüm yayında: neler değişti', "New version is out: what's changed")}<Icon name="arrow" size={15} />
          </a>
        )}
        <h1>{t(<>Discord'a ve engelli sitelere <span className="sheen">VPN'siz</span> bağlan.</>, <>Open Discord and blocked sites <span className="sheen">without a VPN</span>.</>)}</h1>
        <p className="lead">{t("LocalDNS kendi cihazında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok, ücret yok.",
          "LocalDNS runs on your own device: it finds addresses over encrypted DNS and sends the first packet of each connection in a form your provider's filter can't read. No servers, no accounts, no cost.")}</p>
        <div className="cta-row">
          {d.file
            ? <a className="btn btn-primary btn-lg" href={d.href} download><Icon name="down" />{d.label}{APP.version && <small>v{APP.version}</small>}</a>
            : <a className="btn btn-primary btn-lg" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(); }}><Icon name="down" />{t('Kurulum', 'Install')}</a>}
          <a className="btn btn-glass btn-lg" href="#nasil">{t('Nasıl çalışır', 'How it works')}<Icon name="arrow" size={18} /></a>
        </div>
        <p className="alt-os">
          {t('Diğer sistemler: ', 'Also for ')}
          {others.map(([os, label, href], i) => [
            i > 0 && <span key={`s${os}`} aria-hidden="true">·</span>,
            href ? <a key={os} href={href} download>{label}</a> : <a key={os} href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(os); }}>{label}</a>,
          ])}
        </p>
        {win && (
          <div className="ssnote" role="note">
            <Icon name="info" size={17} />
            <span>
              <b>{t('Windows uyarı verirse: ', 'If Windows warns you: ')}</b>
              {t(<><kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>. Dosya henüz imzalı olmadığı için çıkar. <a href="#smartscreen">Neden?</a></>,
                <><kbd>More info</kbd> › <kbd>Run anyway</kbd>. It shows because the file isn't signed yet. <a href="#smartscreen">Why?</a></>)}
            </span>
          </div>
        )}
        <Ticker />
        </div>
        <figure className="stage">
          <Chips demo={demo} />
          <AppDemo demo={demo} />
          <figcaption className="stage-cap">{t('Dene: bu pencere uygulama gibi çalışır, gerçek bağlantı yapmaz.', 'Try it: this window works like the app but makes no real connection.')}</figcaption>
        </figure>
      </div>
    </header>
  );
}
