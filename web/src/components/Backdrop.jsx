import { useEffect } from 'react';

// Sayfanın arkasındaki büyük düz daireler (yalnızca kaydırınca yer değiştirir) ve yüzeylerde imleci izleyen ışık.
const SHINE = '.scene, .hcard, .card, .inst li, .qa, .mode, .btn';

export default function Backdrop() {
  // imleç yüzeyin üstündeyken ışık yansımasını imlecin altına taşı
  useEffect(() => {
    if (window.matchMedia('(hover: none)').matches) return undefined;
    let raf = 0;
    let last = null;
    const onMove = (e) => {
      const el = e.target.closest?.(SHINE);
      if (!el) return;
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
    document.addEventListener('pointerleave', onLeave);
    return () => {
      cancelAnimationFrame(raf);
      document.removeEventListener('pointermove', onMove);
      document.removeEventListener('pointerleave', onLeave);
    };
  }, []);

  return (
    <div className="bgfx" aria-hidden="true">
      <i className="b1" /><i className="b2" /><i className="b3" /><i className="b4" />
    </div>
  );
}
