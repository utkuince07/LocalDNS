// Sayfa yenilenince (ya da geri gelince) kalınan yere döner. Sayfa JavaScript ile çizildiği için tarayıcının
// kendi hatırlaması içerik gelmeden çalışıp başa atıyordu; konum burada saklanır, sayfa çizilince uygulanır.
export function keepScroll() {
  if (typeof window === 'undefined') return;
  const key = `ld.y:${location.pathname}`;
  try { history.scrollRestoration = 'manual'; } catch { /* eski tarayıcı */ }
  addEventListener('pagehide', () => {
    try { sessionStorage.setItem(key, String(Math.round(scrollY))); } catch { /* gizli pencere */ }
  });
  const nav = performance.getEntriesByType?.('navigation')?.[0]?.type;
  if (location.hash || (nav !== 'reload' && nav !== 'back_forward')) return;
  let y = 0;
  try { y = Number(sessionStorage.getItem(key)) || 0; } catch { return; }
  if (y > 0) requestAnimationFrame(() => requestAnimationFrame(() => scrollTo({ top: y, behavior: 'instant' })));
}
