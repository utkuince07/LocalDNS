import { useState } from 'react';
import Icon from './Icons.jsx';
import Eyebrow from './Eyebrow.jsx';
import PTabs from './PTabs.jsx';
import { FAQ, FAQ_CATS } from '../data.js';
import { t } from '../i18n.js';
import { useWindowEvent } from '../hooks.js';

// #smartscreen gibi bir bağlantıyla gelinirse o soru açılır
const hashIndex = () => FAQ.findIndex((f) => f.id && `#${f.id}` === window.location.hash);

export default function Faq() {
  const [open, setOpen] = useState(() => Math.max(hashIndex(), 0));
  const [cat, setCat] = useState('all');
  // açılacak soru seçili grupta yoksa "Tümü"ne geçilir
  const show = (i) => {
    if (i < 0) return;
    setOpen(i);
    setCat((c) => (c === 'all' || FAQ[i].cat === c ? c : 'all'));
  };
  useWindowEvent('hashchange', () => show(hashIndex()));
  // arama bir soruyu seçince o soru açılır
  useWindowEvent('ld:faq', (e) => show(e.detail));
  const tabs = FAQ_CATS.map((c) => ({ ...c, count: c.id === 'all' ? FAQ.length : FAQ.filter((f) => f.cat === c.id).length }));
  const list = FAQ.map((f, i) => ({ f, i })).filter(({ f }) => cat === 'all' || f.cat === cat);
  return (
    <section className="band f-grey" id="sss">
      <div className="wrap faq">
        <div className="faqh">
          <Eyebrow id="sss" />
          <h2>{t('Sık sorulan sorular', 'Frequently asked questions')}</h2>
          <p className="lead mt">{t('Sorun yaşarsan uygulamadaki Loglar sekmesi neyin olduğunu gösterir.', 'If something goes wrong, the Logs tab in the app shows what happened.')}</p>
          <PTabs items={tabs} value={cat} onChange={setCat} label={t('Soru grupları', 'Question groups')} idPrefix="sss" />
        </div>
        <div className="faqc">
          <div className="acc" role="tabpanel" id={`sss-p-${cat}`} aria-labelledby={`sss-t-${cat}`} key={cat}>
            {list.map(({ f, i }, k) => {
              const isOpen = open === i;
              return (
                <div className={`qa ${isOpen ? 'open' : ''}`} key={f.q} id={f.id} style={{ '--d': `${Math.min(k, 8) * 40}ms` }}>
                  <h3>
                    <button aria-expanded={isOpen} aria-controls={`faq-${i}`} id={`faqb-${i}`} onClick={() => setOpen(isOpen ? -1 : i)}>
                      {f.q}<Icon name="plus" size={20} className="pm" />
                    </button>
                  </h3>
                  <div className="ans" id={`faq-${i}`} role="region" aria-labelledby={`faqb-${i}`}>
                    <div><p>{f.a}</p></div>
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </section>
  );
}
