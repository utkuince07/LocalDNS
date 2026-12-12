import Icon from './Icons.jsx';
import { TRANSPARENCY } from '../data.js';

// LocalDNS neyi görür, nereye bağlanır: uygulamanın internete çıktığı her yer
export default function Transparency() {
  const t = TRANSPARENCY;
  return (
    <section className="band" id="seffaflik">
      <div className="wrap">
        <h2>Nereye bağlanır, neyi görür?</h2>
        <p className="lead">
          Hesap, sunucu, reklam ya da kullanım istatistiği yok. LocalDNS'in internete çıktığı her yer aşağıda;
          hepsi <a href="https://github.com/utkuince07/LocalDNS">açık kaynak kodunda</a> görülebilir.
        </p>
        <ul className="tplist">
          {t.goes.map((g) => (
            <li className="card" key={g.to}>
              <div className="cic"><Icon name={g.icon} size={20} /></div>
              <div>
                <h3>{g.to}</h3>
                <p className="tpwhen">{g.when}</p>
                <p>{g.what}</p>
              </div>
            </li>
          ))}
        </ul>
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
