import AppDemo from './AppDemo.jsx';
import Icon from './Icons.jsx';
import { DNS_LIST } from '../useAppDemo.js';
import { APP, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// İndirme: ziyaretçinin sistemine göre tek düğme; diğer sistemler altta yazıyla.
// Windows ve Android dosyayı indirir; Linux ve macOS kurulum bölümüne iner (komutla kurulum orada).
function DownloadRow() {
  const d = myDownload();
  const others = [['windows', 'Windows', APP.setup], ['android', 'Android', APP.apk], ['linux', 'Linux'], ['mac', 'macOS']].filter(([os]) => os !== d.os);
  return (
    <>
      <div className="hbtns">
        {d.file && (d.os === 'windows' || d.os === 'android')
          ? <a className="btn btn-p btn-lg" href={d.href} download><Icon name="down" size={19} />{d.label}{APP.version && <small>v{APP.version}</small>}</a>
          : <a className="btn btn-p btn-lg" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(d.os === 'ios' ? null : d.os); }}><Icon name="down" size={19} />{d.os === 'ios' ? t('Kurulum', 'Install') : d.label}</a>}
        <a className="btn btn-g btn-lg" href="#nasil">{t('Nasıl çalışır', 'How it works')}</a>
      </div>
      <p className="alt-os">
        {t('Diğer sistemler: ', 'Also for ')}
        {others.map(([os, label, href], i) => [
          i > 0 && <span key={`s${os}`} aria-hidden="true">·</span>,
          href ? <a key={os} href={href} download>{label}</a> : <a key={os} href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(os); }}>{label}</a>,
        ])}
      </p>
      {d.os === 'windows' && (
        <div className="ssw" role="note">
          <Icon name="info" size={17} />
          <span>
            <b>{t('Windows uyarı verirse: ', 'If Windows warns you: ')}</b>
            {t(<><kbd>Ek bilgi</kbd> › <kbd>Yine de çalıştır</kbd>. Dosya henüz imzalı olmadığı için çıkar. <a href="#smartscreen">Neden?</a></>,
              <><kbd>More info</kbd> › <kbd>Run anyway</kbd>. It shows because the file isn't signed yet. <a href="#smartscreen">Why?</a></>)}
          </span>
        </div>
      )}
    </>
  );
}

// Pencerenin çevresindeki durum kartları: demo penceresiyle aynı durumu gösterir (bağlanınca değişir)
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
    <div key={c.cls} className={`hchip ${c.cls} ${c.state}`} aria-hidden="true">
      <span className="ci"><Icon name={c.icon} size={17} /></span>
      <span><small>{c.k}</small><b>{c.v}</b></span>
    </div>
  ));
}

// Başlığı kelimelere böler: her kelime kendi maskesinden sırayla yükselir (bkz. site.css HAREKET)
function words(parts) {
  let i = 0;
  const out = [];
  parts.forEach(([text, grad]) => text.split(' ').forEach((w) => {
    if (i) out.push(' ');
    out.push(<span className="w" key={i}><span className={grad ? 'gt' : undefined} style={{ '--i': i }}>{w}</span></span>);
    i += 1;
  }));
  return out;
}

const TRUST = [
  ['server', t('Sunucu yok', 'No servers')],
  ['user', t('Hesap yok', 'No account')],
  ['block', t('Telemetri yok', 'No telemetry')],
  ['code', t('Açık kaynak (MIT)', 'Open source (MIT)')],
];

export default function Hero({ demo }) {
  return (
    <header className="hero" id="top">
      <div className="container hgrid">
        <div className="hcopy">
          {APP.version
            ? <a className="badge" href="yenilikler.html"><span className="live" aria-hidden="true" /><b>v{APP.version}</b>{' '}{t('yayında: neler değişti', "is out: what's changed")}<Icon name="arrow" size={14} /></a>
            : <span className="badge"><span className="live" aria-hidden="true" />{t('Ücretsiz ve açık kaynak', 'Free and open source')}</span>}
          <h1>{t(words([["Discord'a ve engelli sitelere"], ["VPN'siz", true], ['bağlan.']]), words([['Open Discord and blocked sites'], ['without a VPN.', true]]))}</h1>
          <p className="lead">{t(<>LocalDNS <strong>kendi cihazında</strong> çalışır: adresleri şifreli DNS'ten bulur, bağlantının ilk paketini sağlayıcının filtresinin okuyamayacağı biçimde gönderir. Ücretsizdir.</>,
            <>LocalDNS runs <strong>on your own device</strong>: it finds addresses over encrypted DNS and sends the first packet of each connection in a form your provider's filter can't read. It's free.</>)}</p>
          <DownloadRow />
          <ul className="trust">
            {TRUST.map(([i, l]) => <li key={l}><Icon name={i} size={16} />{l}</li>)}
          </ul>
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

// Çalıştığı yerler: durağan şerit
const PLATS = [['pc', 'Windows 10 / 11'], ['phone', 'Android 7+'], ['tv', 'Android TV'], ['pc', 'Linux'], ['pc', 'macOS 11+']];
export function Platforms() {
  return (
    <div className="pstrip" aria-label={t('Çalıştığı yerler', 'Runs on')}>
      <div className="container">
        <em>{t('Çalıştığı yerler', 'Runs on')}</em>
        <ul>{PLATS.map(([i, l]) => <li key={l}><Icon name={i} size={17} />{l}</li>)}</ul>
      </div>
    </div>
  );
}
