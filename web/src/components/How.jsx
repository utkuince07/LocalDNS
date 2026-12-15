import PacketScene from './PacketScene.jsx';
import { RACE, STRATS } from '../data.js';

const MAX = 240; // zaman ekseni (ms)

// ClientHello'nun baytları: ad kısmı vurgulu, kesim noktası işaretli
function HelloStrip() {
  const cells = ['16', '03', '01', '02', '00', '01', '…', 'd', 'i', 's', 'c', 'o', 'r', 'd', '.', 'c', 'o', 'm', '…'];
  return (
    <div className="strip" aria-hidden="true">
      {cells.map((c, i) => (
        <span key={i} className={`${i >= 7 && i <= 17 ? 'nm' : ''} ${i === 10 ? 'cut' : ''}`}>{c}</span>
      ))}
    </div>
  );
}

export default function How() {
  return (
    <section className="band paper tint" id="nasil">
      <div className="wrap">
        <div className="shead">
          <h2>Engel iki yerde, LocalDNS ikisini de aşar</h2>
          <p className="lead">Sağlayıcılar önce DNS'te yanlış adres verir, sonra bağlantının ilk paketindeki site adını (SNI) okuyup keser.</p>
        </div>
        <PacketScene />
        <div className="how">
          <article className="hcard">
            <h3>1. Doğru adres</h3>
            <p>Her ad sağlayıcının DNS'ine ve şifreli DNS'e (DoH) birlikte sorulur. Cevaplar farklıysa site engellidir.</p>
            <div className="dnsv" aria-label="Örnek DNS cevapları">
              <div className="bad"><span>Sağlayıcı DNS</span><b>195.175.254.2</b><small>engel sayfası</small></div>
              <div className="ok"><span>Şifreli DNS</span><b>162.159.137.232</b><small>gerçek sunucu</small></div>
            </div>
          </article>
          <article className="hcard">
            <h3>2. Okunamayan ilk paket</h3>
            <p>Bağlantının ilk paketi adın ortasından bölünür ya da araya filtreyi şaşırtan bir bayt girer. Sunucu paketi eksiksiz alır.</p>
            <HelloStrip />
            <ul className="strats">{STRATS.map((s) => <li key={s.id} title={s.text}>{s.name}</li>)}</ul>
          </article>
          <article className="hcard">
            <h3>3. En hızlı yöntem kazanır</h3>
            <p>Yöntemler kademeli yarışla denenir: kesilen yöntemin yerine hemen sıradaki geçer, ilk cevap alan kazanır ve o site için hatırlanır.</p>
            <div className="race" aria-label="Örnek yarış">
              {RACE.map((r) => (
                <div key={r.name} className={`rr ${r.win ? 'win' : r.res === 'kesildi' ? 'cut' : 'stop'}`}>
                  <span>{r.name}</span>
                  <div className="rt"><i style={{ left: `${(r.start / MAX) * 100}%`, width: `${((r.end - r.start) / MAX) * 100}%` }} /></div>
                  <b>{r.res}</b>
                </div>
              ))}
              <small className="rax">0 ms<span>{MAX} ms</span></small>
            </div>
          </article>
        </div>
      </div>
    </section>
  );
}
