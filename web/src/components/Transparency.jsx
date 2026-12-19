import Icon from './Icons.jsx';
import { APP, TRANSPARENCY } from '../data.js';
import { t as tr } from '../i18n.js';

// LocalDNS neyi görür, nereye bağlanır: uygulamanın internete çıktığı her yer
export default function Transparency() {
  const t = TRANSPARENCY;
  return (
    <section className="section" id="seffaflik">
      <div className="container privacy">
        <div className="side">
          <div className="head">
            <span className="eyebrow">{tr('Gizlilik', 'Privacy')}</span>
            <h2>{tr('Nereye bağlanır, neyi görür?', 'Where does it connect, and what does it see?')}</h2>
            <p className="lead">
              {tr("Hesap, sunucu, reklam ya da kullanım istatistiği yok. LocalDNS'in internete çıktığı her yer burada; hepsini ", 'No accounts, servers, ads or usage statistics. Every place LocalDNS connects to is listed here; you can check all of it in the ')}
              {APP.github ? <a href={APP.github}>{tr('açık kaynak kodunda', 'open source code')}</a> : tr('açık kaynak kodunda', 'open source code')}{tr(' denetleyebilirsin.', '.')}
            </p>
          </div>
          <div className="pcard glass never">
            <h3>{tr('Hiç gönderilmeyenler', 'Never sent')}</h3>
            <ul>{t.never.map((n) => <li key={n}><Icon name="close" size={16} />{n}</li>)}</ul>
          </div>
          <div className="pcard glass local">
            <h3>{tr('Yalnızca cihazında kalanlar', 'Stays only on your device')}</h3>
            <ul>{t.local.map((n) => <li key={n}><Icon name="check" size={16} />{n}</li>)}</ul>
            <p className="note">{tr("Hepsi LocalDNS'in kendi klasöründe durur. İstatistikleri İstatistik sekmesinden sıfırlayabilir, klasörü silip hepsini kaldırabilirsin.", "All of it lives in LocalDNS's own folder. Reset statistics from the Statistics tab, or delete the folder to remove everything.")}</p>
          </div>
        </div>
        <div>
          <div className="conns" role="list" aria-label={tr("LocalDNS'in bağlandığı yerler", 'Where LocalDNS connects')}>
            {t.goes.map((g) => (
              <div className="conn glass" role="listitem" key={g.to}>
                <span className="ci"><Icon name={g.icon} size={19} /></span>
                <h4>{g.to}</h4>
                <span className="when">{g.when}</span>
                <p>{g.what}</p>
              </div>
            ))}
          </div>
          <p className="sitenote">{t.site}</p>
        </div>
      </div>
    </section>
  );
}
