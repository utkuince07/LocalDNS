import { useState } from 'react';
import Icon from './Icons.jsx';
import PTabs from './PTabs.jsx';
import TrayMenu from './TrayMenu.jsx';
import { APP, FEATURES, FEAT_CATS, MODES, SITETEST } from '../data.js';
import { t } from '../i18n.js';

function Tile({ w, label, icon, title, text, children }) {
  return (
    <article className={`tile glass ${w}`}>
      <span className="tlab"><Icon name={icon} size={15} />{label}</span>
      <h3>{title}</h3>
      {text && <p>{text}</p>}
      <div className="vis">{children}</div>
    </article>
  );
}

function Bento({ demo }) {
  return (
    <div className="bento">
      <Tile w="w4" icon="power" label={t('Tek düğme', 'One button')}
        title={t('Discord da, engelli siteler de: tek dokunuşla', 'Discord and blocked sites, with one tap')}
        text={t("Mod seçmek yok: bağlanınca ikisi birlikte açılır, Windows'ta da telefonda da. Kesince her şey geri alınır.", 'No modes to pick: connect and both open together, on Windows and on your phone. Disconnect and everything is undone.')}>
        <div className="two">
          {MODES.map((m) => (
            <div className="mcard" key={m.id}>
              <div className="mh"><i><Icon name={m.icon} size={18} /></i>{m.name}</div>
              <ul>{m.points.map((p) => { const no = /^(IP|Can't)/.test(p); return <li key={p} className={no ? 'no' : ''}><Icon name={no ? 'block' : 'check'} size={15} />{p}</li>; })}</ul>
            </div>
          ))}
        </div>
      </Tile>
      <Tile w="w2" icon="block" label={t('Reklam engeli', 'Ad blocker')}
        title={t('Reklam ve zararlı siteler, bağlanmadan kesilir', 'Ads and malicious sites, stopped before they load')}>
        <div className="blist" aria-label={t('Örnek engellenenler', 'Example blocked list')}>
          {[['ads.doubleclick.net', 4], ['app-measurement.com', 2], ['googlesyndication.com', 1]].map(([h, n]) => (
            <div key={h}><Icon name="block" size={15} /><span>{h}</span><em>×{n}</em></div>
          ))}
          <div className="tot"><span>{t('Normal liste', 'Normal list')}</span><b>{t('~174 bin adres', '~174k addresses')}</b></div>
        </div>
      </Tile>
      <Tile w="w2" icon="scan" label={t('Site testi', 'Site test')}
        title={t('Engelin türünü sade bir cümleyle söyler', 'Tells you the kind of block in plain words')}>
        <div className="trows" aria-label={t('Örnek site testi', 'Example site test')}>
          {[0, 1, 3, 5].map((i) => { const [k, v, c] = SITETEST[i]; return <div key={k} className={c}><span>{k}</span><b>{v}</b></div>; })}
        </div>
      </Tile>
      <Tile w="w2" icon="shield" label={t('Yedek yollar', 'Fallbacks')}
        title={t('Şifreli DNS engellenirse kendiliğinden yol değiştirir', 'Switches paths by itself if encrypted DNS is blocked')}>
        <div className="path">
          <div className="on">DNS-over-HTTPS<em>{t('çalışıyor', 'working')}</em></div>
          <div>DNS-over-TLS</div>
          <div>IPv6</div>
          <div>{t('Başka güvenli DNS', 'Another secure DNS')}</div>
          <div className="last">{t("Sağlayıcının DNS'i", "Provider's DNS")}<em>{t('son çare, uyarır', 'last resort, warns')}</em></div>
        </div>
      </Tile>
      <Tile w="w2" icon="tray" label={t('Sistem tepsisi', 'System tray')}
        title={t('Pencereyi kapat, bağlantı açık kalsın', 'Close the window, stay connected')}>
        <div className="trayvis"><TrayMenu demo={demo} /></div>
      </Tile>
      <Tile w="w3" icon="head" label={t('Ses', 'Voice')}
        title={t('Ses doğrudan gider, oyuna dokunulmaz', "Voice goes direct, games aren't touched")}
        text={t('Discord ses sunucuları güvenli DNS ile bulunur, ses doğrudan bağlanır. Sürücü kurulmaz; gecikme ana sayfada görünür.', 'Discord voice servers are found over secure DNS and voice connects directly. No driver is installed; latency shows on the home screen.')}>
        <div className="upd">
          <div className="upd-row"><span className="dot g" /><b>rotterdam1234.discord.media</b><small>38 ms</small></div>
          <div className="upd-row"><Icon name="check" size={16} /><span>{t('Ses ve oyun paketleri olduğu gibi geçer', 'Voice and game packets pass untouched')}</span></div>
        </div>
      </Tile>
      <Tile w="w3" icon="down" label={t('Güncelleme', 'Updates')}
        title={t('Kendini günceller, sen onaylarsan', 'Updates itself, when you say so')}
        text={t('Sağ üstteki ışık turuncu yanınca dokun: yeni sürüm uygulamanın içinde indirilir, SHA-256 özetiyle doğrulanır ve kurulur. Ayarların kalır.', 'When the light in the top right turns orange, tap it: the new version downloads inside the app, is verified with its SHA-256 checksum and installed. Your settings stay.')}>
        <div className="upd">
          <div className="upd-row"><span className="dot o" /><b>{t('Yeni sürüm var', 'New version available')}</b><small>{APP.version ? `v${APP.version}` : ''}</small></div>
          <div className="upd-row"><span className="dot g" /><b>{t('En son sürümdesin', "You're up to date")}</b><small>{t('doğrulandı', 'verified')}</small></div>
        </div>
      </Tile>
    </div>
  );
}

// Bütün özellikler: dört gruba ayrılmış, hepsi isteğe bağlı
function AllFeatures() {
  const [cat, setCat] = useState(FEAT_CATS[0].id);
  const tabs = FEAT_CATS.map((c) => ({ ...c, count: FEATURES.filter((f) => f.cat === c.id).length }));
  return (
    <div className="more">
      <div className="more-head">
        <div>
          <h3>{t('Ve daha fazlası', 'And a lot more')}</h3>
          <p>{t('Hepsi isteğe bağlı. Hiçbiri senin haberin olmadan açılmaz; açılışta başlatma ve bağlanma varsayılan olarak kapalıdır.', 'All optional. Nothing turns on without you knowing; starting and connecting at boot are off by default.')}</p>
        </div>
        <PTabs items={tabs} value={cat} onChange={setCat} label={t('Özellik grupları', 'Feature groups')} idPrefix="oz" />
      </div>
      <div className="flist fgrid" role="tabpanel" id={`oz-p-${cat}`} aria-labelledby={`oz-t-${cat}`} key={cat}>
        {FEATURES.filter((f) => f.cat === cat).map((f, i) => (
          <article className="fitem glass" key={f.title} style={{ '--d': `${i * 45}ms` }}>
            <span className="fi"><Icon name={f.icon} size={19} /></span>
            <h4>{f.title}</h4>
            <p>{f.text}</p>
          </article>
        ))}
      </div>
    </div>
  );
}

export default function Features({ demo }) {
  return (
    <section className="section" id="ozellikler">
      <div className="container">
        <div className="head center">
          <span className="eyebrow">{t('Özellikler', 'Features')}</span>
          <h2>{t('Bağlan ve unut.', 'Connect and forget about it.')}</h2>
          <p className="lead">{t('Discord, engelli siteler, reklam engeli ve yedek DNS yolları tek uygulamada. Ayar gerekmez; istersen her şeyi değiştirebilirsin.', 'Discord, blocked sites, ad blocking and fallback DNS paths in one app. No setup needed; change anything you like.')}</p>
        </div>
        <Bento demo={demo} />
        <AllFeatures />
      </div>
    </section>
  );
}
