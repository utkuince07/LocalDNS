import { useEffect, useState } from 'react';
import Icon from './Icons.jsx';
import { APP, FAQ } from '../data.js';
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
    try { // başka sayfadaki aramadan gelindiyse o soru açılır
      const k = sessionStorage.getItem('ld.faq');
      if (k != null) { sessionStorage.removeItem('ld.faq'); setOpen(+k); }
    } catch { /* gizli pencere */ }
    const fromSearch = (e) => setOpen(e.detail); // aramadan gelinirse o soru açılır
    window.addEventListener('hashchange', go);
    window.addEventListener('ld:faq', fromSearch);
    return () => { window.removeEventListener('hashchange', go); window.removeEventListener('ld:faq', fromSearch); };
  }, []);
  return (
    <section className="section" id="sss">
      <div className="container faq">
        <div className="side">
          <div className="head">
            <span className="eyebrow">{t('SSS', 'FAQ')}</span>
            <h2>{t('Sık sorulan sorular', 'Frequently asked questions')}</h2>
            <p className="lead">{t('Sorun yaşarsan uygulamadaki Loglar sekmesi neyin olduğunu gösterir.', 'If something goes wrong, the Logs tab in the app shows what happened.')}</p>
          </div>
          <div className="help">
            {APP.discuss && <a className="glass" href={APP.discuss}><Icon name="chat" size={19} />{t('Soru sor', 'Ask a question')}<Icon name="arrow" size={16} /></a>}
            {APP.issue && <a className="glass" href={APP.issue}><Icon name="bug" size={19} />{t('Sorun bildir', 'Report a problem')}<Icon name="arrow" size={16} /></a>}
          </div>
        </div>
        <div className="acc">
          {FAQ.map((f, i) => {
            const isOpen = open === i;
            return (
              <div className={`qa glass ${isOpen ? 'open' : ''}`} key={f.q} id={f.id}>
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
