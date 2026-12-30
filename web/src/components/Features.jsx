import { useState } from 'react';
import Icon from './Icons.jsx';
import Eyebrow from './Eyebrow.jsx';
import PTabs from './PTabs.jsx';
import { FEATURES, FEAT_CATS } from '../data.js';
import { t } from '../i18n.js';
import { useWindowEvent } from '../hooks.js';

// Ayarlardaki diğer özellikler: dört gruba ayrılmış, hepsi isteğe bağlı
export default function Features() {
  const [cat, setCat] = useState(FEAT_CATS[0].id);
  // arama bir özelliği seçince onun sekmesi açılır
  useWindowEvent('ld:feat', (e) => {
    const f = FEATURES.find((x) => x.title === e.detail);
    if (f) setCat(f.cat);
  });
  const tabs = FEAT_CATS.map((c) => ({ ...c, count: FEATURES.filter((f) => f.cat === c.id).length }));
  return (
    <section className="band" id="ozellikler">
      <div className="wrap">
        <Eyebrow id="ozellikler" />
        <div className="shead">
          <h2>{t('Başka neler var?', 'What else is there?')}</h2>
          <p className="lead">{t('Hepsi isteğe bağlı. Hiçbiri senin haberin olmadan açılmaz; açılışta başlatma ve bağlanma varsayılan olarak kapalıdır.', 'All optional. Nothing turns on without you knowing; starting and connecting at boot are off by default.')}</p>
        </div>
        <PTabs items={tabs} value={cat} onChange={setCat} label={t('Özellik grupları', 'Feature groups')} idPrefix="oz" />
        <div className="grid3 fgrid" role="tabpanel" id={`oz-p-${cat}`} aria-labelledby={`oz-t-${cat}`} key={cat}>
          {FEATURES.filter((f) => f.cat === cat).map((f, i) => (
            <article className="card tile lift tilt" key={f.title} style={{ '--d': `${i * 45}ms` }}>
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
