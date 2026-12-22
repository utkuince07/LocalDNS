// Site içi aramanın mantığı: dizin, puanlama, metin parçası ve vurgulama aralıkları.
// DOM'a ve React'e dokunmaz: tarayıcıda da testlerde de aynı çalışır. Aranan kelime hiçbir yere gönderilmez.
import { APP, FAQ, FEATURES, MODES, NAV, TRANSPARENCY } from './data.js';
import { t } from './i18n.js';

/**
 * Türkçe harfleri sadeleştirir: "ışık" ile "isik", "Güncelleme" ile "guncelleme" eşleşir.
 * Uzunluk korunur (her harf tek harfe iner), böylece bulunan konum asıl metinde de geçerlidir.
 * @param {string} s
 */
export const fold = (s) => s.toLocaleLowerCase('tr').normalize('NFD').replace(/[\u0300-\u036f]/g, '')
  .replace(/ı/g, 'i').replace(/ş/g, 's').replace(/ğ/g, 'g').replace(/ç/g, 'c').replace(/ö/g, 'o').replace(/ü/g, 'u');

/** Aranan metni kelimelere böler. @param {string} q */
export const tokenize = (q) => fold(q).split(/\s+/).filter(Boolean);

export const GROUPS = {
  sec: t('Bölümler', 'Sections'),
  feat: t('Özellikler', 'Features'),
  faq: t('Sık sorulanlar', 'FAQ'),
  inst: t('Kurulum', 'Install'),
  priv: t('Gizlilik', 'Privacy'),
  page: t('Sayfalar', 'Pages'),
};

const PLATFORMS = [
  ['windows', 'Windows', 'pc', t('Kurulum dosyası, Windows uyarısı, yönetici izni', 'Setup file, Windows warning, administrator permission')],
  ['android', 'Android', 'phone', t('Telefon, tablet ve Android TV; uygulama dosyası (APK)', 'Phone, tablet and Android TV; app file (APK)')],
  ['linux', 'Linux', 'pc', t('Tek komutla kurulum, tek dosya (LocalDNS-linux.run)', 'One-command install, single file (LocalDNS-linux.run)')],
  ['mac', 'macOS', 'pc', t('Homebrew ya da tek komutla kurulum', 'Homebrew or one-command install')],
];

/**
 * @typedef {{ id?: string, os?: string, faq?: number, feat?: string, href?: string }} Target
 * @typedef {{ g: keyof GROUPS, icon: string, title: string, kw?: string, text?: string, go: Target, ft: string, fx: string }} Item
 */

/** Aranabilir her şey: bölümler, özellikler, SSS, kurulum, gizlilik ve diğer sayfalar. @returns {Item[]} */
export function buildIndex() {
  const items = [];
  NAV.forEach((n) => items.push({ g: 'sec', icon: 'arrow', title: n.label, go: { id: n.id } }));
  items.push({ g: 'sec', icon: 'arrow', title: t('Tanıtım videosu', 'Promo video'), go: { id: 'video' } });
  items.push({ g: 'sec', icon: 'down', title: t('İndir ve kur', 'Download and install'), go: { id: 'kurulum' } });
  MODES.forEach((m) => items.push({ g: 'feat', icon: m.icon, title: m.name, text: [m.lead, ...m.points].join(' '), go: { id: 'uygulama' } }));
  FEATURES.forEach((f) => items.push({ g: 'feat', icon: f.icon, title: f.title, text: f.text, go: { feat: f.title } }));
  // sorunun kimliği (ör. smartscreen) başlıkta geçiyormuş gibi aranır
  FAQ.forEach((f, i) => items.push({ g: 'faq', icon: 'info', title: f.q, kw: f.id, text: f.a, go: { faq: i } }));
  PLATFORMS.forEach(([id, label, icon, text]) => items.push({ g: 'inst', icon, title: t(`${label} için indir ve kur`, `Download and install for ${label}`), text, go: { os: id } }));
  TRANSPARENCY.goes.forEach((x) => items.push({ g: 'priv', icon: x.icon, title: x.to, text: `${x.when}. ${x.what}`, go: { id: 'seffaflik' } }));
  items.push({ g: 'priv', icon: 'shield', title: t('Hiç gönderilmeyenler', 'Never sent'), text: TRANSPARENCY.never.join(', '), go: { id: 'seffaflik' } });
  items.push({ g: 'page', icon: 'down', title: t('Yenilikler: sürüm notları', "What's new: release notes"), text: t('Her sürümde ne değişti', 'What changed in each version'), go: { href: 'yenilikler.html' } });
  if (APP.github) items.push({ g: 'page', icon: 'code', title: t('GitHub: kaynak kod', 'GitHub: source code'), text: t('Açık kaynak, MIT lisansı', 'Open source, MIT license'), go: { href: APP.github } });
  items.push({ g: 'page', icon: 'lock', title: t('Gizlilik politikası', 'Privacy policy'), text: '', go: { href: 'gizlilik.html' } });
  return items.map((x) => ({ ...x, ft: fold(x.kw ? `${x.title} ${x.kw}` : x.title), fx: fold(x.text || '') }));
}

/** Türkçe ekler için kaba kök: "güncelleme" ile "günceller", "kurulumu" ile "kurulum" eşleşsin. @param {string} w */
export const stem = (w) => (w.length >= 7 ? w.slice(0, -3) : w.length >= 5 ? w.slice(0, -2) : null);

/**
 * Puan: başlıkta kelime başı eşleşme > başlıkta geçen > kökü başlıkta > metinde geçen > kökü metinde.
 * Her kelime bir yerde geçmeli; geçmeyen varsa 0.
 * @param {Item} item @param {string[]} words
 */
export function score(item, words) {
  let s = 0;
  for (const w of words) {
    const i = item.ft.indexOf(w);
    if (i === 0 || (i > 0 && /[\s"'(/-]/.test(item.ft[i - 1]))) s += 10;
    else if (i > 0) s += 6;
    else if (item.fx.includes(w)) s += 2;
    else {
      const st = stem(w);
      if (st && item.ft.includes(st)) s += 5;
      else if (st && item.fx.includes(st)) s += 1;
      else return 0;
    }
  }
  return s + (item.g === 'sec' ? 2 : 0) + (item.g === 'inst' ? 3 : 0);
}

/**
 * Sonuçlar: boşken bölümler, kurulum ve ilk iki soru; yazınca en iyi 12 sonuç,
 * aynı gruptakiler bir arada (grupların sırası en iyi sonuçlarına göre).
 * @param {Item[]} index @param {string[]} words
 */
export function search(index, words) {
  if (!words.length) return index.filter((x) => x.g === 'sec' || x.g === 'inst' || (x.g === 'faq' && x.go.faq < 2));
  const top = index.map((x) => ({ x, s: score(x, words) })).filter((r) => r.s > 0)
    .sort((a, b) => b.s - a.s).slice(0, 12).map((r) => r.x);
  const firstOf = new Map();
  top.forEach((x, i) => { if (!firstOf.has(x.g)) firstOf.set(x.g, i); });
  return top.map((x, i) => ({ x, k: firstOf.get(x.g) * 100 + i })).sort((a, b) => a.k - b.k).map((r) => r.x);
}

/** Sonuçları sırayla gruplara ayırır; her sonuç listedeki sırasını (n) taşır. */
export function groupResults(results) {
  const out = [];
  results.forEach((r, n) => {
    if (!out.length || out[out.length - 1].g !== r.g) out.push({ g: r.g, items: [] });
    out[out.length - 1].items.push({ r, n });
  });
  return out;
}

/** Metinde aranan kelimenin geçtiği yerden en fazla ~110 harflik parça. */
export function snippet(text, ftext, words, max = 110) {
  if (!text) return '';
  let at = -1;
  for (const w of words) { const i = ftext.indexOf(w); if (i >= 0 && (at < 0 || i < at)) at = i; }
  if (at < 0 || text.length <= max) return text.length > max ? `${text.slice(0, max - 2)}…` : text;
  const from = Math.max(0, at - 30);
  return `${from ? '…' : ''}${text.slice(from, from + max - 2)}…`;
}

/**
 * Vurgulanacak aralıklar [başlangıç, bitiş): örtüşmeyen, sıralı. Katlanmış metin asıl metinden
 * farklı uzunluktaysa (ör. birleşik harfler) vurgu yapılmaz.
 * @param {string} text @param {string[]} words @returns {[number, number][]}
 */
export function highlights(text, words) {
  const f = fold(text);
  if (f.length !== text.length || !words.length) return [];
  const hits = [];
  words.map((w) => (f.includes(w) ? w : stem(w) || w)).forEach((w) => {
    for (let i = f.indexOf(w); i >= 0 && w; i = f.indexOf(w, i + w.length)) hits.push([i, i + w.length]);
  });
  hits.sort((a, b) => a[0] - b[0] || b[1] - a[1]);
  const out = [];
  for (const h of hits) if (!out.length || h[0] >= out[out.length - 1][1]) out.push(h);
  return out;
}
