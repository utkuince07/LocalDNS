import { useState } from 'react';
import Icon from './Icons.jsx';
import { FAQ } from '../data.js';

export default function Faq() {
  const [open, setOpen] = useState(0);
  return (
    <section className="band" id="sss">
      <div className="wrap faq">
        <div>
          <h2>Sık sorulan sorular</h2>
          <p className="lead mt">Sorun yaşarsan uygulamadaki Loglar sekmesi neyin olduğunu gösterir.</p>
        </div>
        <div className="acc">
          {FAQ.map((f, i) => {
            const isOpen = open === i;
            return (
              <div className={`qa ${isOpen ? 'open' : ''}`} key={f.q}>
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
