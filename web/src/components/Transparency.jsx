import Eyebrow from './Eyebrow.jsx';
import Icon from './Icons.jsx';
import { STACK, TRANSPARENCY } from '../data.js';
import { t as tr } from '../i18n.js';

// LocalDNS neyi görür, nereye bağlanır: uygulamanın internete çıktığı her yer, tek tabloda
export default function Transparency() {
  const t = TRANSPARENCY;
  return (
    <section className="band" id="seffaflik">
      <div className="wrap">
        <Eyebrow id="seffaflik" />
        <div className="shead">
          <h2>{tr('Nereye bağlanır, neyi görür?', 'Where does it connect, and what does it see?')}</h2>
          <p className="lead">
            {tr("Hesap, sunucu, reklam ya da kullanım istatistiği yok. LocalDNS'in internete çıktığı her yer aşağıda; hepsi ", 'No accounts, servers, ads or usage statistics. Every place LocalDNS connects to is listed below; you can check all of it in the ')}
            <a href="https://github.com/utkuince07/LocalDNS">{tr('açık kaynak kodunda', 'open source code')}</a>{tr(' görülebilir.', '.')}
          </p>
        </div>
        <div className="tptable gl" role="table" aria-label={tr("LocalDNS'in bağlandığı yerler", 'Where LocalDNS connects')}>
          <div className="tprow tphead" role="row">
            <span role="columnheader">{tr('Nereye', 'Where')}</span><span role="columnheader">{tr('Ne zaman', 'When')}</span><span role="columnheader">{tr('Ne gider', 'What is sent')}</span>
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
            <h3>{tr('Hiç gönderilmeyenler', 'Never sent')}</h3>
            <ul className="tpx">{t.never.map((n) => <li key={n}><Icon name="close" size={16} />{n}</li>)}</ul>
          </div>
          <div className="card">
            <h3>{tr('Yalnızca cihazında kalanlar', 'Stays only on your device')}</h3>
            <ul className="tpok">{t.local.map((n) => <li key={n}><Icon name="check" size={16} />{n}</li>)}</ul>
            <p className="tpnote">{tr("Hepsi LocalDNS'in kendi klasöründe durur. İstatistikleri İstatistik sekmesinden sıfırlayabilir, klasörü silip hepsini kaldırabilirsin.", "All of it lives in LocalDNS's own folder. Reset statistics from the Statistics tab, or delete the folder to remove everything.")}</p>
          </div>
        </div>
        <div className="card tpstack">
          <h3>{tr('Neyle yapıldı', 'What it is built with')}</h3>
          <dl>
            {STACK.map((x) => (
              <div key={x.tech}><dt>{x.part}</dt><dd><b>{x.tech}</b><span>{x.note}</span></dd></div>
            ))}
          </dl>
          <p className="tpnote">{tr("Windows'ta arka planda yaklaşık 55–60 MB bellek kullanır (motor tek başına 7–12 MB). Bu ölçüm her değişiklikte GitHub'da gerçek bir Windows makinesinde yapılır.", 'On Windows it uses about 55–60 MB of memory in the background (the engine alone 7–12 MB). This is measured on a real Windows machine on GitHub after every change.')}</p>
        </div>
        <p className="tpnote">{t.site}</p>
      </div>
    </section>
  );
}
