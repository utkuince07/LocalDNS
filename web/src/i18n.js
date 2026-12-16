// Site dili: Türkçe ya da İngilizce. Seçim localStorage'da (ld.lang) durur; seçilmediyse tarayıcının diline bakılır.
// Metinler kullanıldıkları yerde t('Türkçe', 'English') ile yazılır; dil değişince sayfa yeniden yüklenir.
export const LANGS = [['tr', 'Türkçe'], ['en', 'English']];
const KEY = 'ld.lang';

function pick() {
  if (typeof window === 'undefined') return 'tr';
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
  window.location.reload();
}
