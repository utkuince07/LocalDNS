import { useLayoutEffect, useRef } from 'react';

// Liquid glass seçim damlası: sekme, bölüm ve seçim gruplarında seçili öğenin arkasındaki cam yeni öğeye akar.
// Yolda gidiş yönünde uzar ve (varsa <b> katmanıyla) berrak bir merceğe dönüşür, varınca hafifçe ezilip oturur.
// Yalnızca transform ve opacity değişir (WAAPI): ekran kartında çalışır, telefonda akıcıdır.
// Hızlı ardışık seçimlerde yarım kalan animasyon iptal edilir, yenisi o anki konumdan başlar.

const still = () => typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

function flow(el, from, to, axisX) {
  const dx = to.x - from.x; const dy = to.y - from.y;
  const d = Math.hypot(dx, dy) || 1;
  const ux = Math.abs(dx) / d; const uy = Math.abs(dy) / d;
  const st = Math.min(1, d / 140); // kısa yolda az uzar
  const T = (x, y, sx, sy) => `translate(${x.toFixed(1)}px,${y.toFixed(1)}px) scale(${sx.toFixed(3)},${sy.toFixed(3)})`;
  const s0x = from.w / to.w; const s0y = axisX ? 1 : from.h / to.h;
  const kf = [
    { offset: 0, transform: T(from.x + (from.w - to.w) / 2, from.y + (axisX ? 0 : (from.h - to.h) / 2), s0x, s0y), easing: 'cubic-bezier(.45,0,.55,1)' },
    { offset: 0.4, transform: T(from.x + dx * 0.64, from.y + dy * 0.64, 1 + 0.28 * ux * st - 0.12 * uy * st, 1 + 0.28 * uy * st - 0.12 * ux * st), easing: 'cubic-bezier(.2,.7,.3,1)' },
    { offset: 0.7, transform: T(to.x + dx * 0.03, to.y + dy * 0.03, 1 - 0.07 * ux * st + 0.045 * uy * st, 1 - 0.07 * uy * st + 0.045 * ux * st), easing: 'ease-in-out' },
    { offset: 0.87, transform: T(to.x - dx * 0.008, to.y - dy * 0.008, 1 + 0.02 * ux * st, 1 + 0.02 * uy * st), easing: 'ease-out' },
    { offset: 1, transform: T(to.x, to.y, 1, 1) },
  ];
  el.__a?.forEach((a) => a.cancel());
  const dur = 340 + st * 90; // hızlı ama okunur: 340-430 ms
  const list = [el.animate(kf, { duration: dur })];
  const tint = el.querySelector(':scope > i'); const lens = el.querySelector(':scope > b');
  if (tint && lens) {
    list.push(tint.animate([{ opacity: 1 }, { opacity: 0.22, offset: 0.3 }, { opacity: 0.22, offset: 0.58 }, { opacity: 1 }], { duration: dur, easing: 'ease-in-out' }));
    list.push(lens.animate([{ opacity: 0 }, { opacity: 1, offset: 0.26 }, { opacity: 1, offset: 0.6 }, { opacity: 0 }], { duration: dur, easing: 'ease-in-out' }));
  }
  el.__a = list;
  return dur;
}

// boxRef: grubun kabı, indRef: damla, sel: seçili öğenin seçicisi, dep: seçimi değiştiren değer.
// opt.axisX: yalnızca yatay (yükseklik CSS'ten gelir), opt.pad: damla öğeden bu kadar taşar,
// opt.icon: varınca sıçrayacak simgenin seçicisi (seçili öğenin içinde).
export function useLiquidIndicator(boxRef, indRef, sel, dep, opt = {}) {
  const prevRef = useRef(null);
  useLayoutEffect(() => {
    const el = indRef.current;
    if (!el || !boxRef.current) return undefined;
    const pad = opt.pad || 0;
    const measure = () => {
      const b = boxRef.current?.querySelector(sel);
      if (!b) return null;
      return { x: b.offsetLeft - pad, y: opt.axisX ? 0 : b.offsetTop - pad, w: b.offsetWidth + pad * 2, h: b.offsetHeight + pad * 2 };
    };
    const set = (p) => {
      el.style.transform = `translate(${p.x}px,${p.y}px)`;
      el.style.width = `${p.w}px`;
      if (!opt.axisX) el.style.height = `${p.h}px`;
      el.style.opacity = '1';
    };
    const to = measure();
    if (!to) {
      // seçili öğe yok (ör. sayfanın en üstü): damla yerinde söner
      el.__a?.forEach((a) => a.cancel());
      el.style.opacity = '0';
      prevRef.current = null;
    } else {
      const from = prevRef.current;
      set(to);
      prevRef.current = to;
      if (from && (from.x !== to.x || from.y !== to.y) && !still()) {
        const dur = flow(el, from, to, opt.axisX);
        if (opt.icon) {
          boxRef.current.querySelector(`${sel} ${opt.icon}`)?.animate(
            [{ transform: 'scale(1)' }, { transform: 'scale(1.2) rotate(-6deg)', offset: 0.45 }, { transform: 'scale(.96)', offset: 0.75 }, { transform: 'scale(1)' }],
            { duration: 420, delay: dur * 0.45, easing: 'cubic-bezier(.3,.7,.4,1)' },
          );
        }
      }
    }
    // boyut değişirse (döndürme, yazı tipi yüklenmesi, dil) damla sessizce yerine geçer
    const ro = new ResizeObserver(() => { const p = measure(); if (p) { set(p); prevRef.current = p; } });
    ro.observe(boxRef.current);
    return () => ro.disconnect();
  }, [dep]); // eslint-disable-line react-hooks/exhaustive-deps
}
