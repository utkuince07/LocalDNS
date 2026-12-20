import { useState } from 'react';
import Icon from './Icons.jsx';
import TrayMenu from './TrayMenu.jsx';
import { APP, FEATURES, FEAT_CATS, SITETEST } from '../data.js';
import { t } from '../i18n.js';

// Galeri kartı: renkli zemin üstünde cam bir bileşen, altında başlık
function Tile({ wp, size = '', title, meta, desc, children }) {
  return (
    <figure className="tile">
      <div className={`art ${wp} ${size}`}>{children}</div>
      <figcaption>
        <div className="cap"><b>{title}</b><span>{meta}</span></div>
        {desc && <p className="desc">{desc}</p>}
      </figcaption>
    </figure>
  );
}

const Row = ({ k, v, cls = '', icon, n, dk }) => (
  <div className={`wrow gw ${dk ? 'dk' : ''} ${cls}`}>
    {n != null && <span className="n">{n}</span>}
    {icon && <Icon name={icon} size={15} />}
    <span className="k">{k}</span>{v && <span className="v">{v}</span>}
  </div>
);

function tiles(demo) {
  const on = demo.state === 'açık';
  const busy = demo.state === 'başlıyor' || demo.state === 'duruyor';
  return [
    { id: 'tek', cat: 'kullanim', node: (
      <Tile key="tek" wp="wp3" size="tall" title={t('Tek düğme', 'One button')} meta="Windows · Android"
        desc={t('Mod seçmek yok: bağlanınca Discord ve engelli siteler birlikte açılır, kesince her şey geri alınır.', 'No modes to pick: connect and Discord and blocked sites open together; disconnect and everything is undone.')}>
        <div className="pwrap">
          <button className={`power gw ${on ? 'on' : ''}`} onClick={demo.toggle} disabled={busy} aria-pressed={on}
            aria-label={on ? t('Demo: bağlantıyı kes', 'Demo: disconnect') : t('Demo: bağlan', 'Demo: connect')}>
            <Icon name="power" size={44} strokeWidth={2.2} />
          </button>
          <div><b>{on ? t('Bağlı', 'Connected') : busy ? t('Bekle…', 'Wait…') : t('Kapalı', 'Off')}</b>
            <small>{on ? t('Discord ve engelli siteler açık', 'Discord and blocked sites open') : t('Dokun, bağlansın', 'Tap to connect')}</small></div>
        </div>
      </Tile>) },
    { id: 'reklam', cat: 'araclar', node: (
      <Tile key="reklam" wp="wp2" title={t('Reklam ve zararlı site engeli', 'Ad and malicious-site blocking')} meta={t('İsteğe bağlı', 'Optional')}
        desc={t('Reklam, izleyici ve bilinen dolandırıcılık siteleri bağlanmadan önce durur.', 'Ads, trackers and known scam sites are stopped before they connect.')}>
        <div className="wcol">
          <Row icon="block" k="ads.doubleclick.net" v="×4" />
          <Row icon="block" k="app-measurement.com" v="×2" />
          <Row icon="block" k="googlesyndication.com" v="×1" />
          <Row k={t('Normal liste', 'Normal list')} v={t('~174 bin adres', '~174k addresses')} cls="ok" />
        </div>
      </Tile>) },
    { id: 'test', cat: 'araclar', node: (
      <Tile key="test" wp="wp6" size="mid" title={t('Site testi', 'Site test')} meta={t('Ayarlar', 'Settings')}
        desc={t('Engelin türünü ve hangi yöntemin çalıştığını düz bir dille söyler.', 'Tells you the kind of block and which method works, in plain words.')}>
        <div className="wcol">
          {[0, 1, 3, 5].map((i) => { const [k, v, c] = SITETEST[i]; return <Row key={k} k={k} v={v} cls={c} />; })}
        </div>
      </Tile>) },
    { id: 'yedek', cat: 'baglanti', node: (
      <Tile key="yedek" wp="wp4" size="mid" title={t('Yedek DNS yolları', 'Fallback DNS paths')} meta={t('Kendiliğinden', 'Automatic')}
        desc={t('DoH engellenirse DNS-over-TLS, IPv6 ya da başka bir sağlayıcıya geçer.', 'If DoH is blocked it moves to DNS-over-TLS, IPv6 or another provider.')}>
        <div className="wcol">
          <Row n={1} k="DNS-over-HTTPS" v={t('çalışıyor', 'working')} cls="ok" />
          <Row n={2} k="DNS-over-TLS" cls="dim" />
          <Row n={3} k="IPv6" cls="dim" />
          <Row n={4} k={t('Başka güvenli DNS', 'Another secure DNS')} cls="dim" />
          <Row n={5} k={t("Sağlayıcının DNS'i", "Provider's DNS")} v={t('son çare', 'last resort')} cls="dim" />
        </div>
      </Tile>) },
    { id: 'ses', cat: 'baglanti', node: (
      <Tile key="ses" wp="wp5" title={t('Ses doğrudan gider', 'Voice goes direct')} meta="Discord"
        desc={t('Ses ve oyun paketlerine dokunulmaz, sürücü kurulmaz.', 'Voice and game traffic is never touched, and no driver is installed.')}>
        <div className="wcol">
          <div className="wrow gw"><span className="dotg" /><span className="k">rotterdam1234.discord.media</span><span className="v">38 ms</span></div>
          <Row icon="check" k={t('Ses ve oyun paketleri olduğu gibi geçer', 'Voice and game packets pass untouched')} />
        </div>
      </Tile>) },
    { id: 'tepsi', cat: 'kullanim', node: (
      <Tile key="tepsi" wp="wp8" size="mid" title={t('Sistem tepsisinde', 'In the system tray')} meta="Windows"
        desc={t('Pencereyi kapatınca tepsiye iner, bağlantı açık kalır.', 'Close the window and it moves to the tray; the connection stays up.')}>
        <TrayMenu demo={demo} />
      </Tile>) },
    { id: 'guncel', cat: 'kullanim', node: (
      <Tile key="guncel" wp="wp7" title={t('Kendini günceller', 'Updates itself')} meta={APP.version ? `v${APP.version}` : ''}
        desc={t('Yeni sürüm uygulamanın içinde iner, SHA-256 ile doğrulanır; ayarların kalır.', 'New versions download inside the app and are verified with SHA-256; your settings stay.')}>
        <div className="wcol">
          <div className="notif gw"><span className="ap"><Icon name="node" size={18} strokeWidth={2.4} /></span>
            <span><b>LocalDNS</b><span>{t('Yeni sürüm hazır. Dokun, indirilsin ve kurulsun.', 'A new version is ready. Tap to download and install.')}</span></span></div>
          <div className="wrow gw"><span className="doto" /><span className="k">{t('İndiriliyor', 'Downloading')}</span><span className="v">SHA-256 ✓</span></div>
        </div>
      </Tile>) },
    { id: 'android', cat: 'platform', node: (
      <Tile key="android" wp="wp9" title="Android" meta={t('7.0 ve üstü · TV', '7.0 or later · TV')}
        desc={t('Telefonda yerel bir VPN açar; trafik cihazdan dışarı gitmez. İstersen yalnızca seçtiğin uygulamalar.', 'Opens a local VPN on the phone; traffic never leaves the device. Optionally only the apps you choose.')}>
        <div className="wcol">
          <div className="notif gw dk"><span className="ap"><Icon name="node" size={18} strokeWidth={2.4} /></span>
            <span><b>{t('LocalDNS · Bağlı', 'LocalDNS · Connected')}</b><span>{t('Discord ve engelli siteler açık', 'Discord and blocked sites open')}</span></span></div>
          <Row dk icon="phone" k={t('Hızlı ayar kutucuğu', 'Quick settings tile')} v={t('açık', 'on')} cls="ok" />
        </div>
      </Tile>) },
    { id: 'unix', cat: 'platform', node: (
      <Tile key="unix" wp="wp3" title="Linux · macOS" meta={t('Tek komut', 'One command')}
        desc={t('Arayüz tarayıcıda açılır; kesince sistemin DNS ayarı eski haline döner.', 'The interface opens in your browser; disconnecting restores the system DNS.')}>
        <div className="term gw dk" aria-label={t('Terminal örneği', 'Terminal example')}>
          <div><i>$</i> sudo localdns</div>
          <div className="d">{t('arayüz: http://127.0.0.1 açıldı', 'interface: opened http://127.0.0.1')}</div>
          <div className="d">{t('bağlandı · DoH: Cloudflare', 'connected · DoH: Cloudflare')}</div>
        </div>
      </Tile>) },
  ];
}

export default function Features({ demo }) {
  const [cat, setCat] = useState('all');
  const all = tiles(demo);
  const cats = [{ id: 'all', label: t('Tümü', 'All') }, ...FEAT_CATS].map((c) => ({ ...c, n: c.id === 'all' ? all.length : all.filter((x) => x.cat === c.id).length })).filter((c) => c.n);
  const shown = all.filter((x) => cat === 'all' || x.cat === cat);
  const seen = new Set();
  const rest = FEATURES.filter((f) => !seen.has(f.title) && seen.add(f.title));
  return (
    <section className="wrap sec" id="ozellikler">
      <div className="sec-head">
        <div>
          <span className="label">{t('Özellikler', 'Features')}</span>
          <h2>{t('Bağlan ve unut.', 'Connect and forget about it.')}</h2>
          <p>{t('Ayar gerekmez; istersen her şeyi değiştirebilirsin. Kartlardaki örnekler uygulamadaki ekranlardır.', 'No setup needed; change anything you like. The cards show what you see in the app.')}</p>
        </div>
        <div className="filters" role="toolbar" aria-label={t('Kategori', 'Category')}>
          {cats.map((c) => (
            <button key={c.id} className={`fchip ${cat === c.id ? 'on' : ''}`} aria-pressed={cat === c.id} onClick={() => setCat(c.id)}>{c.label}<small>{c.n}</small></button>
          ))}
        </div>
      </div>
      <div className="gallery" key={cat}>{shown.map((x) => x.node)}</div>
      <div className="more">
        <h3>{t('Ve daha fazlası', 'And a lot more')} <span className="fine">· {t('hepsi isteğe bağlı', 'all optional')}</span></h3>
        <ul className="tags">{rest.map((f) => <li key={f.title} title={f.text}><Icon name={f.icon} size={14} />{f.title}</li>)}</ul>
      </div>
    </section>
  );
}
