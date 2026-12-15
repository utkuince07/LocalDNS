import Icon from './Icons.jsx';
import { SITETEST, VERDICTS } from '../data.js';

export default function SiteTest() {
  return (
    <section className="band tint" id="site-testi">
      <div className="wrap stest">
        <div>
          <h2>Açılmayan site için: Site testi</h2>
          <p className="lead mt">Sitenin adresini yaz (Windows'ta Ayarlar'da, Android'de Loglar sekmesinde). Sağlayıcının DNS'i, siteye bağlantı ve her yöntem tek tek denenir; sonuç engelin türünü söyler ve Loglar'a da yazılır.</p>
          <ul className="verd">
            {VERDICTS.map((v) => <li key={v.t} className={v.k}><Icon name={v.k === 'ok' ? 'check' : 'block'} size={18} /><div><b>{v.t}</b><span>{v.d}</span></div></li>)}
          </ul>
        </div>
        <div className="tcard">
          <div className="tin"><span>ornek-site.com</span><b>Test et</b></div>
          <p className="tv">Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: acil veri (ilk bayt), acil veri (ad içinde).</p>
          {SITETEST.map(([k, v, c]) => <div className="trow" key={k}><span>{k}</span><b className={c}>{v}</b></div>)}
          <small className="tnote">Örnek sonuç</small>
        </div>
      </div>
    </section>
  );
}
