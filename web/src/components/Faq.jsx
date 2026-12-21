import { useState } from 'react';
import Icon from './Icons.jsx';
import { FAQ } from '../data.js';
import { t } from '../i18n.js';
import { useWindowEvent } from '../hooks.js';

// #smartscreen gibi bir bağlantıyla gelinirse o soru açılır
const hashIndex = () => FAQ.findIndex((f) => f.id && `#${f.id}` === window.location.hash);

export default function Faq() {
  const [open, setOpen] = useState(() => Math.max(hashIndex(), 0));
  useWindowEvent('hashchange', () => { const i = hashIndex(); if (i >= 0) setOpen(i); });
  // arama bir soruyu seçince o soru açılır
  useWindowEvent('ld:faq', (e) => setOpen(e.detail));
  return (
    <section className="band" id="sss">
      <div className="wrap faq">
        <div>
          <h2>{t('Sık sorulan sorular', 'Frequently asked questions')}</h2>
          <p className="lead mt">{t('Sorun yaşarsan uygulamadaki Loglar sekmesi neyin olduğunu gösterir.', 'If something goes wrong, the Logs tab in the app shows what happened.')}</p>
        </div>
        <div className="acc">
          {FAQ.map((f, i) => {
            const isOpen = open === i;
            return (
              <div className={`qa ${isOpen ? 'open' : ''}`} key={f.q} id={f.id}>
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
    </section>
  );
}
