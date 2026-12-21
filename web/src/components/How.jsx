import { useEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import { RACE, SITETEST } from '../data.js';
import { t } from '../i18n.js';

// "Sen de dene": uygulamadaki site testinin canlandırması. Gerçek bir bağlantı yapılmaz; yazılan ad hiçbir yere gönderilmez.
function TryIt() {
  const [host, setHost] = useState('');
  const [run, setRun] = useState(null); // { host, n }
  const timerRef = useRef(0);
  useEffect(() => () => clearInterval(timerRef.current), []);
  const start = (e) => {
    e.preventDefault();
    const h = (host.trim().toLowerCase().replace(/^https?:\/\//, '').split(/[/?#\s]/)[0] || 'discord.com').slice(0, 60);
    clearInterval(timerRef.current);
    setRun({ host: h, n: 0 });
    let n = 0;
    timerRef.current = setInterval(() => {
      n += 1;
      setRun((r) => r && { ...r, n });
      if (n > SITETEST.length) clearInterval(timerRef.current);
    }, 260);
  };
  return (
    <div className="try rvs">
      <div className="try-h">
        <div>
          <h3>{t('Site testini canlandır', 'Simulate a site test')}</h3>
          <p>{t('Bir site adı yaz; uygulamadaki site testinin nasıl çalıştığını gör.', "Type a site name and see how the app's site test works.")}</p>
        </div>
        <form onSubmit={start} role="search">
          <label className="sr" htmlFor="tryin">{t('Site adı', 'Site name')}</label>
          <input id="tryin" value={host} onChange={(e) => setHost(e.target.value)} placeholder={t('ör. discord.com', 'e.g. discord.com')} autoComplete="off" spellCheck="false" inputMode="url" />
          <button className="btn btn-p" type="submit">{t('Test et', 'Test')}<Icon name="arrow" size={16} /></button>
        </form>
      </div>
      {run && (
        <div className="try-out" aria-live="polite">
          {SITETEST.slice(0, run.n).map(([k, v, c]) => <div className="rows" key={k}><div className={c}><span>{k}</span><b>{v}</b></div></div>)}
          {run.n > SITETEST.length - 1 && (
            <div className="try-res"><Icon name="check" size={18} /><span>{t(<><b>{run.host}</b>: sağlayıcı DNS'te yanlış adres veriyor ve site adını okuyup kesiyor. LocalDNS doğru adresi bulur ve "acil veri" yöntemiyle açar.</>,
              <><b>{run.host}</b>: your provider gives a wrong address in DNS and cuts the connection by reading the site name. LocalDNS finds the right address and opens it with the "urgent data" method.</>)}</span></div>
          )}
        </div>
      )}
      <p className="try-note">{t('Bu bir canlandırmadır: sonuçlar örnektir. Gerçek test, uygulamanın Site testi bölümünde senin ağında yapılır.', "This is a simulation with example results. The real test runs on your network in the app's Site test.")}</p>
    </div>
  );
}

export default function How() {
  return (
    <section className="sec alt" id="nasil">
      <div className="container">
        <div className="sh rv">
          <span className="eyb"><b>02</b>{t('Nasıl çalışır', 'How it works')}</span>
          <h2>{t('Engel iki yerde.', 'Blocking happens twice.')}<br /><span className="gt">{t('LocalDNS ikisini de aşar.', 'LocalDNS gets past both.')}</span></h2>
          <p className="lead">{t("Sağlayıcılar önce DNS'te yanlış adres verir, sonra bağlantının ilk paketindeki site adını (SNI) okuyup keser.", 'Providers first return a wrong address in DNS, then read the site name (SNI) in the first packet of the connection and cut it.')}</p>
        </div>
        <div className="steps rv">
          <article className="step card rvi spot">
            <span className="n">01</span>
            <h3>{t('Doğru adres', 'The right address')}</h3>
            <p>{t("Her ad sağlayıcının DNS'ine ve şifreli DNS'e (DoH) birlikte sorulur. Cevaplar farklıysa site engellidir.", "Each name is looked up with both your provider's DNS and encrypted DNS (DoH). If the answers differ, the site is blocked.")}</p>
            <div className="rows" aria-label={t('Örnek DNS cevapları', 'Example DNS answers')}>
              <div className="bad"><span>{t('Sağlayıcı DNS', 'Provider DNS')}</span><b>195.175.254.2</b></div>
              <div className="ok"><span>{t('Şifreli DNS', 'Encrypted DNS')}</span><b>162.159.137.232</b></div>
            </div>
          </article>
          <article className="step card rvi spot">
            <span className="n">02</span>
            <h3>{t('Okunamayan ilk paket', 'An unreadable first packet')}</h3>
            <p>{t('Bağlantının ilk paketi adın ortasından bölünür ya da araya filtreyi şaşırtan bir bayt girer. Sunucu paketi eksiksiz alır.', 'The first packet is split in the middle of the name, or an extra byte that confuses the filter is slipped in. The server still gets the whole packet.')}</p>
            <div className="rows" aria-label={t('Bölünmüş ilk paket', 'Split first packet')}>
              <div><span>{t('1. parça · filtre yarım ad görür', 'Part 1 · filter sees half a name')}</span><b>… disc</b></div>
              <div className="ok"><span>{t('2. parça · sunucu birleştirir', 'Part 2 · server joins them')}</span><b>ord.com …</b></div>
            </div>
          </article>
          <article className="step card rvi spot">
            <span className="n">03</span>
            <h3>{t('En hızlı yöntem kazanır', 'The fastest method wins')}</h3>
            <p>{t('Yöntemler kademeli yarışla denenir: kesilen yöntemin yerine hemen sıradaki geçer, ilk cevap alan kazanır ve o site için hatırlanır.', 'Methods race in staggered order: when one is cut, the next takes over at once; the first to get an answer wins and is remembered for that site.')}</p>
            <div className="rows" aria-label={t('Örnek yarış', 'Example race')}>
              {RACE.map((r) => (
                <div key={r.name} className={r.win ? 'ok' : r.cut ? 'bad' : ''}>
                  <span>{r.name}</span><b>{r.win ? t('kazandı', 'won') : r.res}</b><em>{r.end - r.start} ms</em>
                </div>
              ))}
            </div>
          </article>
        </div>
        <TryIt />
      </div>
    </section>
  );
}
