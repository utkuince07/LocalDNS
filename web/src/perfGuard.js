// Kasma bekçisi: kaydırırken kare hızı uzun süre düşük kalırsa (yavaş ekran kartı, donanım hızlandırma kapalı)
// sitenin bulanık cam efektlerini kapatıp hafif moda geçer ve bunu hatırlar. Ölçüm yalnızca kaydırma sırasında
// ve sekme görünürken yapılır; site zaten hafif moddaysa hiç çalışmaz.
export function perfGuard() {
  if (typeof window === 'undefined') return;
  const root = document.documentElement;
  if (root.classList.contains('lite') || !window.requestAnimationFrame) return;
  let frames = []; let last = 0; let raf = 0; let idle = 0; let bad = 0;
  const tick = (t) => {
    if (last) frames.push(t - last);
    last = t;
    if (performance.now() - idle > 250) { raf = 0; last = 0; return; } // kaydırma bitti
    raf = requestAnimationFrame(tick);
    if (frames.length >= 45) {
      const s = [...frames].sort((a, b) => a - b);
      const med = s[s.length >> 1];
      frames = [];
      // ortanca kare 30 ms'den uzunsa (33 fps altı) kötü ölçüm; iki kez üst üste olursa hafif moda geç
      bad = med > 30 ? bad + 1 : 0;
      if (bad >= 2) {
        root.classList.add('lite');
        try { localStorage.setItem('ld.lite', '1'); } catch { /* gizli pencere */ }
        removeEventListener('scroll', onScroll);
      }
    }
  };
  const onScroll = () => {
    if (document.hidden) return;
    idle = performance.now();
    if (!raf) raf = requestAnimationFrame(tick);
  };
  addEventListener('scroll', onScroll, { passive: true });
}
