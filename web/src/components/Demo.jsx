import AppDemo from './AppDemo.jsx';
import TrayMenu from './TrayMenu.jsx';

const FACTS = [
  ['Tek dosya', 'LocalDNS.exe; kurulum sihirbazı yok.'],
  ['Tepside çalışır', 'Pencereyi kapatınca saatin yanına iner, bağlantı açık kalır.'],
  ['Loglar sekmesi', 'Her bağlantının hangi yöntemle açıldığını gösterir.'],
];

export default function Demo({ demo }) {
  return (
    <section className="band" id="uygulama">
      <div className="wrap demo2">
        <div className="dtext">
          <h2>Tek düğme, iki mod</h2>
          <p className="lead mt">Modu seç, güç düğmesine bas. Bu pencere uygulamanın kendisi gibi çalışır: düğmeye, modlara ve sekmelere tıkla. Gerçek bağlantı yapmaz.</p>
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
