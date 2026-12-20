import { useEffect } from 'react';
import { initLiquid } from '../liquid.js';

// Cam yüzeylerin arkasında ışık: imleci izleyen leke ve kaydırmada derinlik (kendi kendine akmaz, boşta hiçbir şey çizilmez).
// İmleç bir cam yüzeyin üstündeyken yansıma imlecin altına taşınır (--mx / --my).
export default function Backdrop() {
  useEffect(() => {
    if (window.matchMedia('(hover: none)').matches) return undefined;
    let raf = 0;
    let last = null;
    const onMove = (e) => {
      const el = e.target.closest?.('.glass, .btn, .iconbtn');
      if (!el) { last?.classList.remove('lit-on'); last = null; return; }
      cancelAnimationFrame(raf);
      raf = requestAnimationFrame(() => {
        const r = el.getBoundingClientRect();
        el.style.setProperty('--mx', `${e.clientX - r.left}px`);
        el.style.setProperty('--my', `${e.clientY - r.top}px`);
        if (last && last !== el) last.classList.remove('lit-on');
        el.classList.add('lit-on');
        last = el;
      });
    };
    const onLeave = () => { last?.classList.remove('lit-on'); last = null; };
    document.addEventListener('pointermove', onMove, { passive: true });
    document.documentElement.addEventListener('pointerleave', onLeave);
    return () => {
      cancelAnimationFrame(raf);
      document.removeEventListener('pointermove', onMove);
      document.documentElement.removeEventListener('pointerleave', onLeave);
    };
  }, []);

  // kırılma, eğilme, belirme, jöle ve ışık (liquid.js)
  useEffect(() => initLiquid(), []);

  return (
    <div className="bgfx" aria-hidden="true">
      <div className="bgp"><i className="b1" /><i className="b2" /><i className="b3" /><i className="b4" /><i className="b5" /></div>
      <div className="grid" />
      <i className="bm" />
      <div className="grain" />
    </div>
  );
}
