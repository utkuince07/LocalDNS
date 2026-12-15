import PacketScene from './PacketScene.jsx';
import { RACE } from '../data.js';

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
            <div className="dnsv" aria-label="Bölünmüş ilk paket">
              <div className="mid"><span>1. parça</span><b>16 03 01 … disc</b><small>filtre yarım ad görür</small></div>
              <div className="ok"><span>2. parça</span><b>ord.com …</b><small>sunucu birleştirir</small></div>
            </div>
          </article>
          <article className="hcard">
            <h3>3. En hızlı yöntem kazanır</h3>
            <p>Yöntemler kademeli yarışla denenir: kesilen yöntemin yerine hemen sıradaki geçer, ilk cevap alan kazanır ve o site için hatırlanır.</p>
            <div className="dnsv sm" aria-label="Örnek yarış">
              {RACE.map((r) => (
                <div key={r.name} className={r.win ? 'ok' : r.res === 'kesildi' ? 'bad' : 'mid'}>
                  <span>{r.name}</span><b>{r.win ? 'kazandı' : r.res}<em>{r.end - r.start} ms</em></b>
                </div>
              ))}
            </div>
          </article>
        </div>
      </div>
    </section>
  );
}
