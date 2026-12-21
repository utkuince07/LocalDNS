import { useEffect, useState } from 'react';
import Icon from './Icons.jsx';
import { APP, FAQ } from '../data.js';
import { t } from '../i18n.js';

// İlk açık soru: #smartscreen gibi bir bağlantıyla ya da başka sayfadaki aramadan gelindiyse o soru
function initialOpen() {
  const i = FAQ.findIndex((f) => f.id && `#${f.id}` === window.location.hash);
  if (i >= 0) return i;
  try {
    const k = sessionStorage.getItem('ld.faq');
    if (k != null) return Number(k);
  } catch { /* gizli pencere */ }
  return 0;
}

export default function Faq() {
  const [open, setOpen] = useState(initialOpen);
  useEffect(() => {
    try { sessionStorage.removeItem('ld.faq'); } catch { /* gizli pencere */ }
    const fromHash = () => {
      const i = FAQ.findIndex((f) => f.id && `#${f.id}` === window.location.hash);
      if (i >= 0) setOpen(i);
    };
    const fromSearch = (e) => setOpen(e.detail); // sitedeki aramadan
    window.addEventListener('hashchange', fromHash);
    window.addEventListener('ld:faq', fromSearch);
    return () => { window.removeEventListener('hashchange', fromHash); window.removeEventListener('ld:faq', fromSearch); };
  }, []);
  return (
    <section className="sec alt" id="sss">
      <div className="container">
        <div className="sh rv">
          <span className="eyb"><b>06</b>{t('SSS', 'FAQ')}</span>
          <h2>{t('Sık sorulan', 'Frequently asked')}{' '}<span className="gt">{t('sorular', 'questions')}</span></h2>
          <p className="lead">{t('Sorun yaşarsan uygulamadaki Loglar sekmesi neyin olduğunu gösterir.', 'If something goes wrong, the Logs tab in the app shows what happened.')}</p>
        </div>
        <div className="faqw rvs">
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
          <div className="help">
            {APP.discuss && <a className="btn btn-g" href={APP.discuss}><Icon name="chat" size={18} />{t('Soru sor', 'Ask a question')}</a>}
            {APP.issue && <a className="btn btn-g" href={APP.issue}><Icon name="bug" size={18} />{t('Sorun bildir', 'Report a problem')}</a>}
          </div>
        </div>
      </div>
    </section>
  );
}
