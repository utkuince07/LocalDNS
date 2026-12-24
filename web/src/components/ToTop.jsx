import { useEffect, useState } from 'react';
import Icon from './Icons.jsx';
import { t } from '../i18n.js';

// Yukarı çık: ekranın bir buçuk katı kaydırılınca sağ altta belirir; basınca sayfanın başına gider
export default function ToTop() {
  const [on, setOn] = useState(false);
  useEffect(() => {
    let raf = 0;
    const check = () => { raf = 0; setOn(window.scrollY > window.innerHeight * 1.5); };
    const onScroll = () => { if (!raf) raf = requestAnimationFrame(check); };
    check();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => { window.removeEventListener('scroll', onScroll); cancelAnimationFrame(raf); };
  }, []);
  const go = () => {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    window.scrollTo({ top: 0, behavior: reduce ? 'auto' : 'smooth' });
  };
  return (
    <button type="button" className={`totop${on ? ' on' : ''}`} onClick={go} tabIndex={on ? 0 : -1} aria-hidden={!on}
      aria-label={t('Sayfanın başına dön', 'Back to top')} title={t('Başa dön', 'Back to top')}>
      <Icon name="down" size={20} />
    </button>
  );
}
