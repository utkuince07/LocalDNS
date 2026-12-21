import { useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import Icon from './Icons.jsx';
import { APP, FAQ, FEATURES, NAV, TRANSPARENCY, goInstall } from '../data.js';
import { t } from '../i18n.js';

// Sitede arama: menüdeki büyüteç, Ctrl+K / ⌘K ya da "/" ile açılır.
// Bölümler, özellikler, SSS, kurulum ve gizlilik içinde arar; sonuca basınca oraya gider, gerekirse soruyu açar.
// Her şey tarayıcıda olur: aranan kelime hiçbir yere gönderilmez.

// Türkçe harfleri sadeleştir: "ışık" ile "isik", "Güncelleme" ile "guncelleme" eşleşir.
const fold = (s) => s.toLocaleLowerCase('tr').normalize('NFD').replace(/[\u0300-\u036f]/g, '')
  .replace(/ı/g, 'i').replace(/ş/g, 's').replace(/ğ/g, 'g').replace(/ç/g, 'c').replace(/ö/g, 'o').replace(/ü/g, 'u');

const GROUPS = {
  sec: t('Bölümler', 'Sections'),
  feat: t('Özellikler', 'Features'),
  faq: t('Sık sorulanlar', 'FAQ'),
  inst: t('Kurulum', 'Install'),
  priv: t('Gizlilik', 'Privacy'),
  page: t('Sayfalar', 'Pages'),
};

const PLATFORMS = [
  ['windows', 'Windows', 'pc', t('Kurulum dosyası, SmartScreen uyarısı, yönetici izni', 'Setup file, SmartScreen warning, administrator permission')],
  ['android', 'Android', 'phone', t('APK, yerel VPN, hızlı ayar kutucuğu, Android TV', 'APK, local VPN, quick settings tile, Android TV')],
  ['linux', 'Linux', 'pc', t('Tek komutla kurulum, .deb ve .rpm paketleri', 'One-command install, .deb and .rpm packages')],
  ['mac', 'macOS', 'pc', t('Homebrew ya da tek komutla kurulum', 'Homebrew or one-command install')],
];

function buildIndex(home) {
  const items = [];
  NAV.forEach((n) => items.push({ g: 'sec', icon: 'arrow', title: n.label, go: { id: n.id } }));
  items.push({ g: 'sec', icon: 'down', title: t('İndir ve kur', 'Download and install'), go: { id: 'kurulum' } });
  if (home) {
    document.querySelectorAll('#ozellikler .tile').forEach((el) => {
      const h = el.querySelector('h3')?.textContent || '';
      items.push({ g: 'feat', icon: 'bolt', title: h, text: el.querySelector(':scope > p')?.textContent || '', go: { el } });
    });
  }
  const seen = new Set();
  FEATURES.forEach((f) => {
    if (seen.has(f.title)) return;
    seen.add(f.title);
    items.push({ g: 'feat', icon: f.icon, title: f.title, text: f.text, go: { pill: f.title } });
  });
  FAQ.forEach((f, i) => items.push({ g: 'faq', icon: 'info', title: f.q, text: f.a, go: { faq: i } }));
  PLATFORMS.forEach(([id, label, icon, text]) => items.push({ g: 'inst', icon, title: t(`${label} için indir ve kur`, `Download and install for ${label}`), text, go: { os: id } }));
  TRANSPARENCY.goes.forEach((x) => items.push({ g: 'priv', icon: x.icon, title: x.to, text: `${x.when}. ${x.what}`, go: { id: 'seffaflik' } }));
  items.push({ g: 'priv', icon: 'shield', title: t('Hiç gönderilmeyenler', 'Never sent'), text: TRANSPARENCY.never.join(', '), go: { id: 'seffaflik' } });
  items.push({ g: 'page', icon: 'down', title: t('Yenilikler: sürüm notları', "What's new: release notes"), text: t('Her sürümde ne değişti', 'What changed in each version'), go: { href: 'yenilikler.html' } });
  if (APP.github) items.push({ g: 'page', icon: 'code', title: t('GitHub: kaynak kod', 'GitHub: source code'), text: t('Açık kaynak, MIT lisansı', 'Open source, MIT license'), go: { href: APP.github } });
  items.push({ g: 'page', icon: 'lock', title: t('Gizlilik politikası', 'Privacy policy'), text: '', go: { href: 'gizlilik.html' } });
  return items.map((x) => ({ ...x, ft: fold(x.title), fx: fold(x.text || '') }));
}

const stem = (w) => (w.length >= 7 ? w.slice(0, -3) : w.length >= 5 ? w.slice(0, -2) : null);

// Puan: başlıkta kelime başı eşleşme > başlıkta geçen > metinde geçen. Her kelime bir yerde geçmeli.
function score(item, words) {
  let s = 0;
  for (const w of words) {
    const i = item.ft.indexOf(w);
    if (i === 0 || (i > 0 && /[\s"'(/-]/.test(item.ft[i - 1]))) s += 10;
    else if (i > 0) s += 6;
    else if (item.fx.includes(w)) s += 2;
    else {
      // Türkçe ekler: "güncelleme" ile "günceller", "kurulumu" ile "kurulum" eşleşsin diye kökle dene
      const st = stem(w);
      if (st && item.ft.includes(st)) s += 5;
      else if (st && item.fx.includes(st)) s += 1;
      else return 0;
    }
  }
  return s + (item.g === 'sec' ? 2 : 0) + (item.g === 'inst' ? 3 : 0);
}

// Metinde aranan kelimenin geçtiği yerden kısa bir parça
function snippet(text, ftext, words) {
  if (!text) return '';
  let at = -1;
  for (const w of words) { const i = ftext.indexOf(w); if (i >= 0 && (at < 0 || i < at)) at = i; }
  if (at < 0 || text.length <= 110) return text.length > 110 ? `${text.slice(0, 108)}…` : text;
  const from = Math.max(0, at - 30);
  return `${from ? '…' : ''}${text.slice(from, from + 108)}…`;
}

// Bulunan kelimeleri vurgula (katlanmış metinde bulunur, asıl metinde aynı konumdan kesilir: uzunluk değişmez)
function Mark({ text, words }) {
  const f = fold(text);
  if (f.length !== text.length || !words.length) return text;
  const hits = [];
  words.flatMap((w) => (f.includes(w) ? [w] : [stem(w) || w])).forEach((w) => { let i = f.indexOf(w); while (i >= 0 && w) { hits.push([i, i + w.length]); i = f.indexOf(w, i + w.length); } });
  if (!hits.length) return text;
  hits.sort((a, b) => a[0] - b[0]);
  const out = []; let pos = 0;
  hits.forEach(([a, b]) => {
    if (a < pos) return;
    out.push(text.slice(pos, a), <mark key={a}>{text.slice(a, b)}</mark>);
    pos = b;
  });
  out.push(text.slice(pos));
  return out;
}

function flash(el) {
  if (!el) return;
  el.scrollIntoView({ block: 'center' });
  el.classList.remove('found');
  void el.offsetWidth;
  el.classList.add('found');
  setTimeout(() => el.classList.remove('found'), 2200);
}

function go(target, home) {
  const base = home ? '' : './';
  if (target.href) { window.location.href = target.href; return; }
  if (!home) {
    try {
      if (target.os) sessionStorage.setItem('ld.os', target.os);
      if (target.faq != null) sessionStorage.setItem('ld.faq', String(target.faq));
    } catch { /* gizli pencere */ }
    window.location.href = `${base}#${target.os ? 'kurulum' : target.faq != null ? 'sss' : target.id || 'ozellikler'}`;
    return;
  }
  if (target.os) { goInstall(target.os); return; }
  if (target.faq != null) {
    window.dispatchEvent(new CustomEvent('ld:faq', { detail: target.faq }));
    setTimeout(() => flash(document.querySelectorAll('#sss .qa')[target.faq]), 60);
    return;
  }
  if (target.el) { flash(target.el); return; }
  if (target.pill) { flash([...document.querySelectorAll('#ozellikler .fpills li')].find((li) => li.textContent === target.pill)); return; }
  const el = document.getElementById(target.id);
  el?.scrollIntoView();
  history.replaceState(null, '', `#${target.id}`);
}

// Arama penceresi yalnızca açıkken bağlanır: her açılışta durum (yazı, seçim) kendiliğinden sıfırlanır
export default function Search({ home = true, open, onClose }) {
  return open ? <SearchDialog home={home} onClose={onClose} /> : null;
}

function SearchDialog({ home, onClose }) {
  const [q, setQ] = useState('');
  const [sel, setSel] = useState(0);
  const inputRef = useRef(null);
  const listRef = useRef(null);
  const index = useMemo(() => buildIndex(home), [home]);
  const words = useMemo(() => fold(q).split(/\s+/).filter(Boolean), [q]);

  const results = useMemo(() => {
    if (!words.length) {
      // boşken: bölümler ve en çok aranacaklar
      return index.filter((x) => x.g === 'sec' || x.g === 'inst' || (x.g === 'faq' && x.go.faq < 2));
    }
    return index.map((x) => ({ x, s: score(x, words) })).filter((r) => r.s > 0)
      .sort((a, b) => b.s - a.s).slice(0, 12).map((r) => r.x)
      // aynı gruptakiler bir arada: grupların sırası en iyi sonuçlarına göre
      .map((x, i, arr) => ({ x, k: arr.findIndex((y) => y.g === x.g) * 100 + i })).sort((a, b) => a.k - b.k).map((r) => r.x);
  }, [index, words]);

  // sonuçlar gruplara ayrılır; her sonuç listedeki sırasını (n) taşır
  const groups = useMemo(() => {
    const out = [];
    results.forEach((r, n) => {
      if (!out.length || out[out.length - 1].g !== r.g) out.push({ g: r.g, items: [] });
      out[out.length - 1].items.push({ r, n });
    });
    return out;
  }, [results]);

  useEffect(() => {
    const prev = document.activeElement;
    const raf = requestAnimationFrame(() => inputRef.current?.focus());
    document.documentElement.classList.add('srch-on');
    return () => { cancelAnimationFrame(raf); document.documentElement.classList.remove('srch-on'); prev?.focus?.(); };
  }, []);
  useEffect(() => {
    listRef.current?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' });
  }, [sel]);

  const pick = (r) => { onClose(); setTimeout(() => go(r.go, home), 30); };
  const onKey = (e) => {
    if (e.key === 'Escape') { e.preventDefault(); onClose(); } else if (e.key === 'ArrowDown') { e.preventDefault(); setSel((s) => Math.min(s + 1, results.length - 1)); } else if (e.key === 'ArrowUp') { e.preventDefault(); setSel((s) => Math.max(s - 1, 0)); } else if (e.key === 'Enter' && results[sel]) { e.preventDefault(); pick(results[sel]); }
  };

  // menü dönüşümlü olduğu için pencere gövdeye taşınır (yoksa menünün içine sıkışır)
  return createPortal(
    <div className="sdlg" role="presentation" onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}>
      <div className="srch-box" role="dialog" aria-modal="true" aria-label={t('Sitede ara', 'Search the site')}>
        <div className="srch-field">
          <Icon name="search" size={20} />
          <input ref={inputRef} value={q} onChange={(e) => { setQ(e.target.value); setSel(0); }} onKeyDown={onKey} type="search" enterKeyHint="go"
            placeholder={t('Ara: Discord ses, Android, SmartScreen…', 'Search: Discord voice, Android, SmartScreen…')}
            role="combobox" aria-expanded="true" aria-controls="srch-list" aria-autocomplete="list"
            aria-activedescendant={results[sel] ? `srch-${sel}` : undefined} autoComplete="off" spellCheck="false" />
          <button type="button" className="srch-x" onClick={onClose} aria-label={t('Kapat', 'Close')}><kbd>Esc</kbd><Icon name="close" size={18} /></button>
        </div>
        <div className="srch-list" id="srch-list" role="listbox" aria-label={t('Sonuçlar', 'Results')} ref={listRef}>
          {groups.map(({ g, items }) => (
            <div role="group" aria-labelledby={`srch-g-${g}`} key={g}>
              <div className="srch-g" id={`srch-g-${g}`}>{GROUPS[g]}</div>
              {items.map(({ r, n }) => (
                // Klavye seçimi arama alanından aria-activedescendant ile yapılır; fareyle basınca odak alanda kalır
                // eslint-disable-next-line jsx-a11y-x/click-events-have-key-events
                <div key={`${r.g}${r.title}`} id={`srch-${n}`} role="option" tabIndex={-1} aria-selected={n === sel} className="srch-it"
                  onMouseMove={() => setSel(n)} onMouseDown={(e) => e.preventDefault()} onClick={() => pick(r)}>
                  <i><Icon name={r.icon} size={17} /></i>
                  <span><b><Mark text={r.title} words={words} /></b>{r.text && <small><Mark text={snippet(r.text, r.fx, words)} words={words} /></small>}</span>
                  <Icon name="arrow" size={16} />
                </div>
              ))}
            </div>
          ))}
          {!results.length && <p className="srch-none">{t('Sonuç yok. Başka bir kelime dene ya da', 'No results. Try another word or')} <a href={APP.github ? `${APP.github}/issues` : '#sss'}>{t('soru sor', 'ask a question')}</a>.</p>}
        </div>
        <div className="srch-foot" aria-hidden="true"><span><kbd>↑</kbd><kbd>↓</kbd> {t('seç', 'select')}</span><span><kbd>Enter</kbd> {t('git', 'go')}</span><span>{t('Arama yalnızca tarayıcında yapılır', 'Search runs only in your browser')}</span></div>
      </div>
    </div>,
    document.body,
  );
}
