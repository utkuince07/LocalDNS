import { useState } from 'react';
import Icon from './Icons.jsx';
import PTabs from './PTabs.jsx';
import { FEATURES, FEAT_CATS } from '../data.js';

// Ayarlardaki diğer özellikler: dört gruba ayrılmış, hepsi isteğe bağlı
export default function Features() {
  const [cat, setCat] = useState(FEAT_CATS[0].id);
  const tabs = FEAT_CATS.map((c) => ({ ...c, count: FEATURES.filter((f) => f.cat === c.id).length }));
  return (
    <section className="band tint" id="ozellikler">
      <div className="wrap">
        <h2>Başka neler var?</h2>
        <p className="lead mt">Hepsi isteğe bağlı. Hiçbiri senin haberin olmadan açılmaz; açılışta başlatma ve bağlanma varsayılan olarak kapalıdır.</p>
        <PTabs items={tabs} value={cat} onChange={setCat} label="Özellik grupları" idPrefix="oz" />
        <div className="grid3 fgrid" role="tabpanel" id={`oz-p-${cat}`} aria-labelledby={`oz-t-${cat}`} key={cat}>
          {FEATURES.filter((f) => f.cat === cat).map((f, i) => (
            <article className="card lift" key={f.title} style={{ '--d': `${i * 45}ms` }}>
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
