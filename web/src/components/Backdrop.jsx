import { useEffect } from 'react';
import { initLiquid } from '../liquid.js';

// Cam yüzeylerde imlecin altına kayan yansıma (--mx / --my) ve sıvı cam katmanı
export default function Backdrop() {
  useEffect(() => {
    let last = null; let raf = 0; let ev = null;
    const run = () => {
      raf = 0;
      const e = ev;
      const el = e.target.closest?.('.gw, .gchip');
      if (!el) { last?.classList.remove('lit-on'); last = null; return; }
      const r = el.getBoundingClientRect();
      el.style.setProperty('--mx', `${e.clientX - r.left}px`);
      el.style.setProperty('--my', `${e.clientY - r.top}px`);
      if (last && last !== el) last.classList.remove('lit-on');
      el.classList.add('lit-on');
      last = el;
    };
    const onMove = (e) => { ev = e; if (!raf) raf = requestAnimationFrame(run); };
    document.addEventListener('pointermove', onMove, { passive: true });
    const stop = initLiquid();
    return () => { document.removeEventListener('pointermove', onMove); cancelAnimationFrame(raf); stop?.(); };
  }, []);
  return null;
}
