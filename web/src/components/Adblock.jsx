import { useState } from 'react';
import Icon from './Icons.jsx';
import { ADBLOCK } from '../data.js';

// Reklam engelleyici: soldaki açıklama, sağda uygulamadaki kartın etkileşimli bir kopyası
export default function Adblock() {
  const [on, setOn] = useState(true);
  const [level, setLevel] = useState('normal');
  const count = level === 'normal' ? '174.248' : '234.969';
  return (
    <section className="band" id="reklam">
      <div className="wrap stest">
        <div>
          <h2>Reklamsız internet, ek uygulama olmadan</h2>
          <p className="lead mt">Ayarlar'daki <b>Reklam engelleyici</b>'yi aç: bağlıyken reklam ve izleme adresleri DNS'te kesilir. Liste bir kez indirilir, haftada bir kendiliğinden yenilenir.</p>
          <ul className="verd">
            {ADBLOCK.points.map((v) => <li key={v.t} className={v.k}><Icon name={v.k === 'ok' ? 'check' : 'block'} size={18} /><div><b>{v.t}</b><span>{v.d}</span></div></li>)}
          </ul>
        </div>
        <div className="tcard adcard">
          <div className="adh">
            <b>Reklam engelleyici</b>
            <button type="button" className={`sw ${on ? 'on' : ''}`} role="switch" aria-checked={on} aria-label="Reklam engelleyici" onClick={() => setOn(!on)} />
          </div>
          <div className="adseg" role="radiogroup" aria-label="Engel listesi">
            {[['normal', 'Normal'], ['pro', 'Güçlü']].map(([id, name]) => (
              <button type="button" key={id} role="radio" aria-checked={level === id} className={level === id ? 'on' : ''} disabled={!on} onClick={() => setLevel(id)}>{name}</button>
            ))}
          </div>
          <div className="tin"><span className="dim">İzin verilen: ornek.com</span><b>Kaydet</b></div>
          <p className="tv">{on ? <>Açık · {count} adres · bu oturumda <span>1.287</span> engellendi</> : 'Kapalı.'}</p>
          {ADBLOCK.rows.map(([k, v, c]) => <div className="trow" key={k}><span>{k}</span><b className={on ? c : 'ok'}>{on ? v : 'geçti'}</b></div>)}
          <small className="tnote">Örnek görünüm</small>
        </div>
      </div>
    </section>
  );
}
