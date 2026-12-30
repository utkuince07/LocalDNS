import Eyebrow from './Eyebrow.jsx';
import Icon from './Icons.jsx';
import TrayMenu from './TrayMenu.jsx';
import ErrorBoundary from './ErrorBoundary.jsx';
import { MODES } from '../data.js';
import { t } from '../i18n.js';

const FACTS = [
  [t('Kolay kurulum', 'Easy install'), t("LocalDNS-Setup.exe Başlat menüsüne ekler, Ayarlar › Uygulamalar'dan kaldırılır.", 'LocalDNS-Setup.exe adds a Start menu entry; remove it from Settings › Apps.')],
  [t('Tepside çalışır', 'Lives in the tray'), t('Pencereyi kapatınca saatin yanına iner, bağlantı açık kalır. Yandaki menüyü dene.', 'Close the window and it moves next to the clock; the connection stays on. Try the menu here.')],
  [t('Ayarlar', 'Settings'), t('DNS sunucusu, reklam engelleyici, zararlı site koruması ve site testi tek sayfada.', 'DNS server, ad blocker, malicious-site protection and site test on one page.')],
  [t('Kendini günceller', 'Updates itself'), t('Sağ üstteki ışık yeşilse en son sürümdesin; turuncuysa yeni sürüm tek tıkla kurulur.', 'A green light in the top right means you are up to date; orange means a new version installs with one click.')],
];

// Uygulama: tek düğmenin açtıkları, kısa bilgiler ve tepsi menüsü (üstteki pencereyle aynı durumu paylaşır)
export default function Demo({ demo }) {
  return (
    <section className="band" id="uygulama">
      <div className="wrap">
        <Eyebrow id="uygulama" />
        <div className="shead">
          <h2>{t('Tek düğme: Discord da, engelli siteler de', 'One button: Discord and blocked sites')}</h2>
          <p className="lead">{t("Mod seçmek yok: bağlanınca ikisi birlikte açılır, Windows'ta da telefonda da. Kesince her şey geri alınır.", 'No modes to pick: connect and both open together, on Windows and on your phone. Disconnect and everything is undone.')}</p>
        </div>
        <div className="modes2">
          {MODES.map((m) => (
            <article className={`mode tile m-${m.id} ${m.id === 'discord' ? 'c-stage' : 'c-butter'}`} key={m.id}>
              <div className="mtop"><h3>{m.name}</h3><span className="mic"><Icon name={m.icon} size={26} /></span></div>
              <p className="ml">{m.lead}</p>
              <ul>{m.points.map((p) => <li key={p}><Icon name={/^(Açamadığı|Can't)/.test(p) ? 'block' : 'check'} size={18} />{p}</li>)}</ul>
            </article>
          ))}
        </div>
        <div className="approw">
          <dl className="facts">{FACTS.map(([t, d]) => <div key={t}><dt>{t}</dt><dd>{d}</dd></div>)}</dl>
          <div className="dstage tile c-pink"><ErrorBoundary><TrayMenu demo={demo} /></ErrorBoundary></div>
        </div>
      </div>
    </section>
  );
}
