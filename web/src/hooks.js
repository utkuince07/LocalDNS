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
