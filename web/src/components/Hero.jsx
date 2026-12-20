import AppDemo from './AppDemo.jsx';
import Icon from './Icons.jsx';
import { DNS_LIST } from '../useAppDemo.js';
import { APP, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// Pencerenin çevresindeki cam durum kartları: demo penceresiyle aynı durumu gösterir
function Chips({ demo }) {
  const on = demo.state === 'açık';
  const dns = DNS_LIST.filter(([k]) => demo.dns.includes(k)).map(([, n]) => n).join(' + ');
  const chips = [
    { cls: 'c1', icon: 'head', k: 'Discord', v: on ? (demo.voice ? t('Ses doğrudan bağlı', 'Voice connected directly') : t('Açıldı', 'Open')) : t('Engelli', 'Blocked'), state: on ? 'on' : 'warn' },
    { cls: 'c2', icon: 'lock', k: 'DNS', v: on ? `${dns} · DoH` : t("Sağlayıcının DNS'i", "Provider's DNS"), state: on ? 'on' : '' },
    { cls: 'c3', icon: 'globe', k: t('Engelli siteler', 'Blocked sites'), v: on ? t(`${demo.tunnels} site tünelden açıldı`, `${demo.tunnels} opened via tunnel`) : t('Açılmıyor', "Won't open"), state: on ? 'on' : 'warn' },
    { cls: 'c4', icon: 'block', k: t('Reklam engeli', 'Ad blocker'), v: !demo.ad ? t('Kapalı', 'Off') : on ? t(`${demo.adCount} reklam engellendi`, `${demo.adCount} ads blocked`) : t('Bağlanınca çalışır', 'Works once connected'), state: on && demo.ad ? 'on' : '' },
  ];
  return chips.map((c) => (
    <div key={c.cls} className={`gchip ${c.cls} ${c.state}`} aria-hidden="true">
      <span className="ci"><Icon name={c.icon} size={17} /></span>
      <span><small>{c.k}</small><b>{c.v}</b></span>
    </div>
  ));
}

export default function Hero({ demo }) {
  const d = myDownload();
  const win = d.os === 'windows';
  const others = [['windows', 'Windows', APP.setup], ['android', 'Android', APP.apk], ['linux', 'Linux'], ['mac', 'macOS']].filter(([os]) => os !== d.os);
  return (
    <section className="wrap hero" id="top">
      <p className="meta">
        <span className="dot" aria-hidden="true" />
        <span>{t('Açık kaynak', 'Open source')}</span><i>·</i><span>{t('Ücretsiz', 'Free')}</span><i>·</i>
        <span lang="en">Windows · Android · Linux · macOS</span>
        {APP.version && <><i>·</i><a href="yenilikler.html">v{APP.version} →</a></>}
      </p>
      <h1>{t(<>Discord'a ve engelli sitelere <em>VPN'siz</em> bağlan.</>, <>Open Discord and blocked sites <em>without a VPN</em>.</>)}</h1>
      <p className="lead">{t("LocalDNS kendi cihazında çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Sunucu yok, hesap yok, ücret yok.",
        "LocalDNS runs on your own device: it finds addresses over encrypted DNS and sends the first packet of each connection in a form your provider's filter can't read. No servers, no accounts, no cost.")}</p>
      <div className="cta">
        {d.file
          ? <a className="btn btn-ink btn-lg" href={d.href} download><Icon name="down" size={18} />{d.label}{APP.version && <small>v{APP.version}</small>}</a>
          : <a className="btn btn-ink btn-lg" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(); }}><Icon name="down" size={18} />{t('Kurulum', 'Install')}</a>}
        <a className="btn btn-soft btn-lg" href="#nasil">{t('Nasıl çalışır', 'How it works')}<Icon name="arrow" size={16} /></a>
      </div>
      <p className="alt">
        <span>{t('Diğer sistemler:', 'Also for:')}</span>
        {others.map(([os, label, href]) => (href
          ? <a key={os} href={href} download>{label}</a>
          : <a key={os} href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(os); }}>{label}</a>))}
      </p>
      {win && (
        <p className="note" role="note">
          <Icon name="info" size={16} />
          <span>
            <b>{t('Windows uyarı verirse: ', 'If Windows warns you: ')}</b>
            {t(<><kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>. Dosya henüz imzalı olmadığı için çıkar. <a href="#smartscreen">Neden?</a></>,
              <><kbd>More info</kbd> › <kbd>Run anyway</kbd>. It shows because the file isn't signed yet. <a href="#smartscreen">Why?</a></>)}
          </span>
        </p>
      )}
      <figure className="show" style={{ margin: 0 }}>
        <div className="art wp1">
          <Chips demo={demo} />
          <AppDemo demo={demo} />
        </div>
        <figcaption className="cap">
          <b>{t('Canlı demo: dene, uygulama gibi çalışır', 'Live demo: try it, it works like the app')}</b>
          <span>{t('Gerçek bağlantı yapmaz', 'Makes no real connection')}</span>
        </figcaption>
      </figure>
    </section>
  );
}
