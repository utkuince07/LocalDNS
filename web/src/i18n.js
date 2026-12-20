// Site dili: Türkçe ya da İngilizce. Önce adresteki ?lang=en / ?lang=tr (arama motorları her dili ayrı adreste görür),
// sonra localStorage'daki seçim (ld.lang), o da yoksa tarayıcının dili.
// Metinler kullanıldıkları yerde t('Türkçe', 'English') ile yazılır; dil değişince sayfa yeniden yüklenir.
export const LANGS = [['tr', 'Türkçe'], ['en', 'English']];
const KEY = 'ld.lang';

function pick() {
  if (typeof window === 'undefined') return 'tr';
  const q = new URLSearchParams(window.location.search).get('lang');
  if (q === 'tr' || q === 'en') {
    try { localStorage.setItem(KEY, q); } catch { /* gizli pencere */ }
    return q;
  }
  try {
    const s = localStorage.getItem(KEY);
    if (s === 'tr' || s === 'en') return s;
  } catch { /* gizli pencere */ }
  const n = (navigator.languages?.[0] || navigator.language || '').toLowerCase();
  return n.startsWith('tr') || !n ? 'tr' : 'en';
}

export const lang = pick();
export const t = (tr, en) => (lang === 'en' ? en : tr);
export const locale = lang === 'en' ? 'en-US' : 'tr-TR';

export function setLang(l) {
  try { localStorage.setItem(KEY, l); } catch { /* gizli pencere */ }
  const u = new URL(window.location.href);
  if (u.searchParams.has('lang')) { u.searchParams.set('lang', l); window.location.replace(u.href); } else window.location.reload();
}
