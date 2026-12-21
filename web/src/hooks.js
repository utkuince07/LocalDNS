import { useEffect, useLayoutEffect, useRef } from 'react';

/** Her çizimde en son işleyiciyi tutan ref: dinleyici yeniden bağlanmadan güncel durumu görür. */
export function useLatest(value) {
  const ref = useRef(value);
  useLayoutEffect(() => { ref.current = value; });
  return ref;
}

/**
 * Pencere (ya da verilen hedef) olayını dinler; bileşen kalkınca dinleyici de kalkar.
 * İşleyici değişse bile dinleyici bir kez bağlanır.
 * @param {string} type @param {(e: any) => void} handler @param {EventTarget} [target]
 */
export function useWindowEvent(type, handler, target) {
  const latest = useLatest(handler);
  useEffect(() => {
    const el = target || window;
    const on = (e) => latest.current(e);
    el.addEventListener(type, on);
    return () => el.removeEventListener(type, on);
  }, [type, target, latest]);
}

/** Sitenin bileşenleri arasında küçük olaylar: arama sonucu bir sekmeyi açar, bir soruyu genişletir. */
export const emit = (type, detail) => window.dispatchEvent(new CustomEvent(type, { detail }));

/** Bir öğeye kaydırır ve kısa süre parlatır (arama sonucunun nerede olduğunu gösterir). */
export function flash(el) {
  if (!el) return;
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  el.scrollIntoView({ block: 'center', behavior: reduce ? 'auto' : 'smooth' });
  el.classList.remove('found');
  void el.offsetWidth; // canlandırmayı baştan başlatmak için yeniden yerleşim
  el.classList.add('found');
  setTimeout(() => el.classList.remove('found'), 2200);
}

const reduceMotion = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/**
 * Ekrana giren öğelere bir kez `in` sınıfı ekler; hareketin kendisi CSS'tedir (yalnızca opacity / transform).
 * - `always`: her tarayıcıda izlenir (ör. deneme çubukları).
 * - `reveal`: yalnızca kaydırmaya bağlı CSS animasyonunu bilmeyen tarayıcılarda (Safari, Firefox) izlenir;
 *   o zaman ekranın altında kalanlara `rv` (gizli) eklenir, ekrana girince süzülerek belirir.
 * Hareketi azalt seçiliyse ya da IntersectionObserver yoksa her şey hemen görünür.
 */
export function useInView(always, reveal) {
  useEffect(() => {
    const targets = [...document.querySelectorAll(always)];
    const native = window.CSS?.supports?.('animation-timeline: view()');
    const io = 'IntersectionObserver' in window && !reduceMotion();
    if (reveal && io && !native) {
      for (const el of document.querySelectorAll(reveal)) {
        if (el.getBoundingClientRect().top < window.innerHeight) continue; // zaten görünenler olduğu gibi kalır
        const i = Array.prototype.indexOf.call(el.parentNode.children, el) % 4;
        el.style.setProperty('--rd', `${i * 70}ms`); // yan yana kartlar sırayla gelir
        el.classList.add('rv');
        targets.push(el);
      }
    }
    if (!io) { targets.forEach((el) => el.classList.add('in')); return undefined; }
    const obs = new IntersectionObserver((entries) => {
      for (const e of entries) {
        if (!e.isIntersecting) continue;
        e.target.classList.add('in');
        obs.unobserve(e.target); // bir kez yeter
      }
    }, { rootMargin: '0px 0px -8% 0px' });
    targets.forEach((el) => obs.observe(el));
    return () => obs.disconnect();
  }, [always, reveal]);
}

/**
 * `.tilt` kartları fareyi hafifçe izleyerek eğilir (en çok 4°). Yalnızca fareli cihazlarda;
 * tek bir dinleyici, kare başına en çok bir güncelleme, kartın boyutu yalnızca üzerine gelince ölçülür.
 */
export function useTilt() {
  useEffect(() => {
    if (!window.matchMedia('(hover: hover) and (pointer: fine)').matches || reduceMotion()) return undefined;
    let el = null; let rect = null; let raf = 0; let x = 0; let y = 0;
    const reset = (n) => { n.style.removeProperty('--tx'); n.style.removeProperty('--ty'); };
    const apply = () => {
      raf = 0;
      if (!el) return;
      el.style.setProperty('--tx', `${(((x - rect.left) / rect.width) - 0.5) * 8}deg`);
      el.style.setProperty('--ty', `${(0.5 - ((y - rect.top) / rect.height)) * 8}deg`);
    };
    const onMove = (e) => {
      const n = e.target instanceof Element ? e.target.closest('.tilt') : null;
      if (n !== el) {
        if (el) reset(el);
        el = n;
        rect = n ? n.getBoundingClientRect() : null;
      }
      if (!el) return;
      x = e.clientX; y = e.clientY;
      if (!raf) raf = requestAnimationFrame(apply);
    };
    const onOut = (e) => { if (!e.relatedTarget && el) { reset(el); el = null; } }; // fare pencereden çıktı
    document.addEventListener('pointermove', onMove, { passive: true });
    document.addEventListener('pointerout', onOut, { passive: true });
    return () => {
      document.removeEventListener('pointermove', onMove);
      document.removeEventListener('pointerout', onOut);
      cancelAnimationFrame(raf);
    };
  }, []);
}
