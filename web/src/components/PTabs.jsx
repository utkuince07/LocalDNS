import { useLayoutEffect, useRef } from 'react';

// Liquid glass sekmeler: seçili sekmenin arkasındaki cam damla yeni sekmeye akar.
// Yolda gidiş yönünde uzar ve berrak bir merceğe dönüşür, varınca hafifçe ezilip esneyerek oturur,
// yeni sekmenin simgesi küçük bir sıçrama yapar. Yalnızca transform ve opacity (ekran kartında, telefonda akıcı).
// 2x2 dizilişte (telefon) çapraz geçişler de aynı şekilde akar. Hareketi azalt açıksa damla doğrudan yerine geçer.
const still = () => typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

function flow(el, from, to) {
  const dx = to.x - from.x; const dy = to.y - from.y;
  const d = Math.hypot(dx, dy) || 1;
  const ux = Math.abs(dx) / d; const uy = Math.abs(dy) / d;
  const st = Math.min(1, d / 140); // kısa yolda az uzar
  const T = (x, y, sx, sy) => `translate(${x.toFixed(1)}px,${y.toFixed(1)}px) scale(${sx.toFixed(3)},${sy.toFixed(3)})`;
  const s0x = from.w / to.w; const s0y = from.h / to.h;
  const kf = [
    { offset: 0, transform: T(from.x + (from.w - to.w) / 2, from.y + (from.h - to.h) / 2, s0x, s0y), easing: 'cubic-bezier(.45,0,.55,1)' },
    { offset: 0.42, transform: T(from.x + dx * 0.62, from.y + dy * 0.62, 1 + 0.3 * ux * st - 0.12 * uy * st, 1 + 0.3 * uy * st - 0.12 * ux * st), easing: 'cubic-bezier(.2,.7,.3,1)' },
    { offset: 0.72, transform: T(to.x + dx * 0.035, to.y + dy * 0.035, 1 - 0.08 * ux * st + 0.05 * uy * st, 1 - 0.08 * uy * st + 0.05 * ux * st), easing: 'ease-in-out' },
    { offset: 0.88, transform: T(to.x - dx * 0.01, to.y - dy * 0.01, 1 + 0.025 * ux * st, 1 + 0.025 * uy * st), easing: 'ease-out' },
    { offset: 1, transform: T(to.x, to.y, 1, 1) },
  ];
  el.__a?.forEach((a) => a.cancel());
  const dur = 560 + st * 120;
  const tint = el.querySelector('i'); const lens = el.querySelector('b');
  el.__a = [
    el.animate(kf, { duration: dur }),
    tint.animate([{ opacity: 1 }, { opacity: 0.22, offset: 0.3 }, { opacity: 0.22, offset: 0.6 }, { opacity: 1 }], { duration: dur, easing: 'ease-in-out' }),
    lens.animate([{ opacity: 0 }, { opacity: 1, offset: 0.28 }, { opacity: 1, offset: 0.62 }, { opacity: 0 }], { duration: dur, easing: 'ease-in-out' }),
  ];
}

export default function PTabs({ items, value, onChange, label, idPrefix }) {
  const box = useRef(null);
  const pind = useRef(null);
  const prev = useRef(null);

  useLayoutEffect(() => {
    const el = pind.current;
    const measure = () => {
      const b = box.current?.querySelector('[aria-selected="true"]');
      return b ? { x: b.offsetLeft, y: b.offsetTop, w: b.offsetWidth, h: b.offsetHeight } : null;
    };
    const set = (p) => { el.style.transform = `translate(${p.x}px,${p.y}px)`; el.style.width = `${p.w}px`; el.style.height = `${p.h}px`; el.style.opacity = 1; };
    const to = measure();
    if (!el || !to) return undefined;
    const from = prev.current;
    set(to);
    prev.current = to;
    if (from && (from.x !== to.x || from.y !== to.y) && !still()) {
      flow(el, from, to);
      // yeni sekmenin simgesi damla varınca sıçrar
      box.current.querySelector('[aria-selected="true"] svg')?.animate(
        [{ transform: 'scale(1)' }, { transform: 'scale(1.22) rotate(-6deg)', offset: 0.45 }, { transform: 'scale(.96)', offset: 0.75 }, { transform: 'scale(1)' }],
        { duration: 520, delay: 260, easing: 'cubic-bezier(.3,.7,.4,1)' },
      );
    }
    // boyut değişirse (döndürme, yazı tipi yüklenmesi) damla sessizce yerine geçer
    const ro = new ResizeObserver(() => { const p = measure(); if (p) { set(p); prev.current = p; } });
    if (box.current) ro.observe(box.current);
    return () => ro.disconnect();
  }, [value]);

  const onKey = (e) => {
    const i = items.findIndex((t) => t.id === value);
    let n = -1;
    if (e.key === 'ArrowRight') n = (i + 1) % items.length;
    else if (e.key === 'ArrowLeft') n = (i - 1 + items.length) % items.length;
    else if (e.key === 'Home') n = 0;
    else if (e.key === 'End') n = items.length - 1;
    if (n < 0) return;
    e.preventDefault();
    onChange(items[n].id);
    box.current?.querySelectorAll('button')[n]?.focus();
  };

  return (
    <div className="ptabs glass" role="tablist" aria-label={label} ref={box} onKeyDown={onKey}>
      <span className="pind" ref={pind} aria-hidden="true" style={{ opacity: 0 }}><i /><b /></span>
      {items.map((t) => (
        <button key={t.id} role="tab" id={`${idPrefix}-t-${t.id}`} aria-controls={`${idPrefix}-p-${t.id}`}
          aria-selected={t.id === value} tabIndex={t.id === value ? 0 : -1} onClick={() => onChange(t.id)}>
          {t.icon}{t.label}{t.count != null && <small>{t.count}</small>}
        </button>
      ))}
    </div>
  );
}
