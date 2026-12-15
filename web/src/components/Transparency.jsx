import Icon from './Icons.jsx';
import { TRANSPARENCY } from '../data.js';

// LocalDNS neyi görür, nereye bağlanır: uygulamanın internete çıktığı her yer, tek tabloda
export default function Transparency() {
  const t = TRANSPARENCY;
  return (
    <section className="band" id="seffaflik">
      <div className="wrap">
        <div className="shead">
          <h2>Nereye bağlanır, neyi görür?</h2>
          <p className="lead">
            Hesap, sunucu, reklam ya da kullanım istatistiği yok. LocalDNS'in internete çıktığı her yer aşağıda;
            hepsi <a href="https://github.com/utkuince07/LocalDNS">açık kaynak kodunda</a> görülebilir.
          </p>
        </div>
        <div className="tptable gl" role="table" aria-label="LocalDNS'in bağlandığı yerler">
          <div className="tprow tphead" role="row">
            <span role="columnheader">Nereye</span><span role="columnheader">Ne zaman</span><span role="columnheader">Ne gider</span>
          </div>
          {t.goes.map((g) => (
            <div className="tprow" role="row" key={g.to}>
              <span role="cell" className="tpto"><Icon name={g.icon} size={18} />{g.to}</span>
              <span role="cell" className="tpwhen">{g.when}</span>
              <span role="cell" className="tpwhat">{g.what}</span>
            </div>
          ))}
        </div>
        <div className="tpcols">
          <div className="card">
            <h3>Hiç gönderilmeyenler</h3>
            <ul className="tpx">{t.never.map((n) => <li key={n}><Icon name="close" size={16} />{n}</li>)}</ul>
          </div>
          <div className="card">
            <h3>Yalnızca cihazında kalanlar</h3>
            <ul className="tpok">{t.local.map((n) => <li key={n}><Icon name="check" size={16} />{n}</li>)}</ul>
            <p className="tpnote">Hepsi LocalDNS'in kendi klasöründe durur. İstatistikleri İstatistik sekmesinden sıfırlayabilir, klasörü silip hepsini kaldırabilirsin.</p>
          </div>
        </div>
        <p className="tpnote">{t.site}</p>
      </div>
    </section>
  );
}
