import Icon from './Icons.jsx';
import { SAFETY } from '../data.js';

export default function Safety() {
  return (
    <section className="band" id="guvenli">
      <div className="wrap">
        <h2>Arka planda çalışır, iz bırakmaz</h2>
        <div className="grid3">
          {SAFETY.map((s) => (
            <article className="card lift" key={s.title}>
              <div className="cic"><Icon name={s.icon} size={22} /></div>
              <h3>{s.title}</h3>
              <p>{s.text}</p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
