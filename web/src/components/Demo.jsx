import AppDemo from './AppDemo.jsx';
import TrayMenu from './TrayMenu.jsx';

const FACTS = [
  ['Tek dosya', 'LocalDNS.exe; kurulum sihirbazı yok.'],
  ['Tepside çalışır', 'Pencereyi kapatınca saatin yanına iner, bağlantı açık kalır.'],
  ['Ayarlar', 'DNS sunucusu, reklam engelleyici, ses düzeltmesi ve site testi tek sayfada.'],
  ['Kendini günceller', 'Sağ üstteki ışık yeşilse en son sürümdesin; turuncuysa yeni sürüm tek tıkla kurulur.'],
];

export default function Demo({ demo }) {
  return (
    <section className="band" id="uygulama">
      <div className="wrap demo2">
        <div className="dtext">
          <h2>Tek düğme, iki mod</h2>
          <p className="lead mt">Modu seç, güç düğmesine bas. Bu pencere uygulamanın kendisi gibi çalışır: düğmeye, modlara, sekmelere ve ayarlara tıkla. Gerçek bağlantı yapmaz.</p>
          <dl className="facts">{FACTS.map(([t, d]) => <div key={t}><dt>{t}</dt><dd>{d}</dd></div>)}</dl>
        </div>
        <div className="dstage">
          <AppDemo demo={demo} />
          <TrayMenu demo={demo} />
        </div>
      </div>
    </section>
  );
}
