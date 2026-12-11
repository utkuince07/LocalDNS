import Icon from './Icons.jsx';
import { FEATURES } from '../data.js';

// Ayarlardaki diğer özellikler: hepsi isteğe bağlı
export default function Features() {
  return (
    <section className="band" id="ozellikler">
      <div className="wrap">
        <h2>Ayarlarda başka neler var?</h2>
        <p className="lead mt">Hepsi isteğe bağlı. Hiçbiri senin haberin olmadan açılmaz; açılışta başlatma ve bağlanma varsayılan olarak kapalıdır.</p>
        <div className="grid4">
          {FEATURES.map((f) => (
            <article className="card lift" key={f.title}>
              <div className="cic"><Icon name={f.icon} size={22} /></div>
              <h3>{f.title}</h3>
              <p>{f.text}</p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
