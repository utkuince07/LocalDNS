import Icon from './Icons.jsx';
import TrayMenu from './TrayMenu.jsx';
import { MODES } from '../data.js';

const FACTS = [
  ['Kolay kurulum', "LocalDNS-Setup.exe Başlat menüsüne ekler, Ayarlar › Uygulamalar'dan kaldırılır."],
  ['Tepside çalışır', 'Pencereyi kapatınca saatin yanına iner, bağlantı açık kalır. Yandaki menüyü dene.'],
  ['Ayarlar', 'DNS sunucusu, reklam engelleyici, zararlı site koruması ve site testi tek sayfada.'],
  ['Kendini günceller', 'Sağ üstteki ışık yeşilse en son sürümdesin; turuncuysa yeni sürüm tek tıkla kurulur.'],
];

// Uygulama: tek düğmenin açtıkları, kısa bilgiler ve tepsi menüsü (üstteki pencereyle aynı durumu paylaşır)
export default function Demo({ demo }) {
  return (
    <section className="band" id="uygulama">
      <div className="wrap">
        <div className="shead">
          <h2>Tek düğme: Discord da, engelli siteler de</h2>
          <p className="lead">Mod seçmek yok: bağlanınca ikisi birlikte açılır, Windows'ta da telefonda da. Kesince her şey geri alınır.</p>
        </div>
        <div className="modes2">
          {MODES.map((m) => (
            <article className={`mode m-${m.id}`} key={m.id}>
              <div className="mtop"><span className="mic"><Icon name={m.icon} size={26} /></span><h3>{m.name}</h3></div>
              <p className="ml">{m.lead}</p>
              <ul>{m.points.map((p) => <li key={p}><Icon name={p.startsWith('IP') ? 'block' : 'check'} size={18} />{p}</li>)}</ul>
            </article>
          ))}
        </div>
        <div className="approw">
          <dl className="facts">{FACTS.map(([t, d]) => <div key={t}><dt>{t}</dt><dd>{d}</dd></div>)}</dl>
          <div className="dstage"><TrayMenu demo={demo} /></div>
        </div>
      </div>
    </section>
  );
}
