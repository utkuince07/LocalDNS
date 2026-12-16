import { useEffect, useState } from 'react';
import Icon from './Icons.jsx';
import { FAQ } from '../data.js';
import { t } from '../i18n.js';

export default function Faq() {
  const [open, setOpen] = useState(0);
  // #smartscreen gibi bir bağlantıyla gelinirse o soru açılır
  useEffect(() => {
    const go = () => {
      const i = FAQ.findIndex((f) => f.id && `#${f.id}` === window.location.hash);
      if (i >= 0) setOpen(i);
    };
    go();
    window.addEventListener('hashchange', go);
    return () => window.removeEventListener('hashchange', go);
  }, []);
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
