import { useDeferredValue, useEffect, useId, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import Icon from './Icons.jsx';
import { APP, goInstall } from '../data.js';
import { t } from '../i18n.js';
import { emit, flash, useWindowEvent } from '../hooks.js';
import { GROUPS, buildIndex, groupResults, highlights, search, snippet, tokenize } from '../search.js';

// Sitede arama: menüdeki büyüteç, Ctrl+K / ⌘K ya da "/" ile açılır.
// Bölümler, özellikler, SSS, kurulum ve gizlilik içinde arar; sonuca basınca oraya gider, gerekirse
// özelliğin sekmesini ya da soruyu açar. Her şey tarayıcıda olur: aranan kelime hiçbir yere gönderilmez.

const PENDING = 'ld.go';

/** Arama sonucuna git. Ana sayfada değilsek hedef saklanır, ana sayfa açılınca oraya gidilir. */
export function goTo(target, home = true) {
  if (target.href) { window.location.href = target.href; return; }
  if (!home) {
    try { sessionStorage.setItem(PENDING, JSON.stringify(target)); } catch { /* gizli pencere */ }
    window.location.href = './';
    return;
  }
  if (target.os) { goInstall(target.os); return; }
  if (target.faq != null) {
    emit('ld:faq', target.faq);
    requestAnimationFrame(() => flash(document.querySelectorAll('#sss .qa')[target.faq]));
    return;
  }
  if (target.feat) {
    emit('ld:feat', target.feat);
    // sekme değişince kartlar yeniden çizilir: bir sonraki karede ara
    requestAnimationFrame(() => requestAnimationFrame(() => {
      flash([...document.querySelectorAll('#ozellikler article')].find((a) => a.querySelector('h3')?.textContent === target.feat));
    }));
    return;
  }
  document.getElementById(target.id)?.scrollIntoView();
  history.replaceState(null, '', `#${target.id}`);
}

/** Başka sayfadan gelen arama hedefi varsa ona git (ana sayfa açılışında bir kez). */
export function resumePending() {
  let raw = null;
  try { raw = sessionStorage.getItem(PENDING); sessionStorage.removeItem(PENDING); } catch { /* gizli pencere */ }
  if (!raw) return;
  try { goTo(JSON.parse(raw)); } catch { /* bozuk kayıt */ }
}

/** Menüdeki arama düğmesi ve kısayollar; pencere yalnızca açıkken bağlanır (her açılışta sıfırdan). */
export default function Search({ home = true }) {
  const [open, setOpen] = useState(false);
  useWindowEvent('keydown', (e) => {
    if (open) return;
    const typing = /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName) || e.target.isContentEditable;
    if ((e.key === 'k' || e.key === 'K') && (e.ctrlKey || e.metaKey)) { e.preventDefault(); setOpen(true); }
    else if (e.key === '/' && !typing && !e.ctrlKey && !e.metaKey && !e.altKey) { e.preventDefault(); setOpen(true); }
  });
  const mac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
  return (
    <>
      <button type="button" className="themeb sbtn" onClick={() => setOpen(true)} aria-haspopup="dialog"
        aria-keyshortcuts="Control+K Meta+K /" aria-label={t('Sitede ara', 'Search the site')}
        >
        <Icon name="search" size={19} />
        <span className="tip" aria-hidden="true">{t('Ara', 'Search')} <kbd>{mac ? '⌘K' : 'Ctrl K'}</kbd></span>
      </button>
      {open && <SearchDialog home={home} onClose={() => setOpen(false)} />}
    </>
  );
}

function Highlight({ text, words }) {
  const hits = highlights(text, words);
  if (!hits.length) return text;
  const out = [];
  let pos = 0;
  hits.forEach(([a, b]) => { out.push(text.slice(pos, a), <mark key={a}>{text.slice(a, b)}</mark>); pos = b; });
  out.push(text.slice(pos));
  return out;
}

function SearchDialog({ home, onClose }) {
  const [q, setQ] = useState('');
  const [sel, setSel] = useState(0);
  const inputRef = useRef(null);
  const listRef = useRef(null);
  const baseId = useId();
  const index = useMemo(() => buildIndex(), []);
  // yazarken alan hiç beklemez; sonuç listesi bir adım geriden gelebilir
  const dq = useDeferredValue(q);
  const words = useMemo(() => tokenize(dq), [dq]);
  const results = useMemo(() => search(index, words), [index, words]);
  const groups = useMemo(() => groupResults(results), [results]);
  const cur = Math.min(sel, Math.max(results.length - 1, 0));

  // açılınca odak alana, kapanınca açan düğmeye; arkadaki sayfa kaymaz
  useEffect(() => {
    const prev = document.activeElement;
    inputRef.current?.focus();
    document.documentElement.classList.add('srch-on');
    return () => { document.documentElement.classList.remove('srch-on'); prev?.focus?.(); };
  }, []);
  useEffect(() => {
    listRef.current?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' });
  }, [cur, results]);

  const pick = (r) => { onClose(); requestAnimationFrame(() => goTo(r.go, home)); };
  const onKey = (e) => {
    const move = { ArrowDown: 1, ArrowUp: -1, PageDown: 5, PageUp: -5 }[e.key];
    if (e.key === 'Escape') { e.preventDefault(); onClose(); }
    else if (move) { e.preventDefault(); setSel(Math.max(0, Math.min(cur + move, results.length - 1))); }
    else if (e.key === 'Enter' && results[cur]) { e.preventDefault(); pick(results[cur]); }
    else if (e.key === 'Tab') e.preventDefault(); // odak pencerede kalır: tek odaklanılabilir öğe arama alanı
  };
  const optId = (n) => `${baseId}-o${n}`;

  // menü sabit konumlu olduğu için pencere gövdeye taşınır (yoksa menünün içine sıkışır)
  return createPortal(
    <div className="sdlg" role="presentation" onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}>
      <div className="sbox" role="dialog" aria-modal="true" aria-label={t('Sitede ara', 'Search the site')}>
        <div className="sfield">
          <Icon name="search" size={20} />
          <input ref={inputRef} value={q} onChange={(e) => { setQ(e.target.value); setSel(0); }} onKeyDown={onKey} type="search" enterKeyHint="go"
            placeholder={t('Ara: Discord ses, Android, SmartScreen…', 'Search: Discord voice, Android, SmartScreen…')}
            role="combobox" aria-expanded="true" aria-controls={`${baseId}-list`} aria-autocomplete="list"
            aria-activedescendant={results[cur] ? optId(cur) : undefined} autoComplete="off" spellCheck="false" />
          <button type="button" className="sx" tabIndex={-1} onClick={onClose} aria-label={t('Kapat', 'Close')}><kbd>Esc</kbd></button>
        </div>
        <div className="slist" id={`${baseId}-list`} role="listbox" aria-label={t('Sonuçlar', 'Results')} ref={listRef}>
          {groups.map(({ g, items }) => (
            <div role="group" aria-labelledby={`${baseId}-g-${g}`} key={g}>
              <div className="sgrp" id={`${baseId}-g-${g}`}>{GROUPS[g]}</div>
              {items.map(({ r, n }) => (
                // Klavye seçimi arama alanından aria-activedescendant ile yapılır; fareyle basınca odak alanda kalır
                // eslint-disable-next-line jsx-a11y-x/click-events-have-key-events
                <div key={`${r.g}${r.title}`} id={optId(n)} role="option" tabIndex={-1} aria-selected={n === cur} className="sit"
                  onMouseMove={() => n !== cur && setSel(n)} onMouseDown={(e) => e.preventDefault()} onClick={() => pick(r)}>
                  <i><Icon name={r.icon} size={17} /></i>
                  <span>
                    <b><Highlight text={r.title} words={words} /></b>
                    {r.text && <small><Highlight text={snippet(r.text, r.fx, words)} words={words} /></small>}
                  </span>
                  <Icon name="arrow" size={16} className="sgo" />
                </div>
              ))}
            </div>
          ))}
          {!results.length && (
            <p className="snone" role="status">
              {t('Sonuç yok. Başka bir kelime dene ya da', 'No results. Try another word or')}{' '}
              <a href={APP.github ? `${APP.github}/issues` : '#sss'}>{t('soru sor', 'ask a question')}</a>.
            </p>
          )}
        </div>
        <div className="sfoot" aria-hidden="true">
          <span><kbd>↑</kbd><kbd>↓</kbd> {t('seç', 'select')}</span>
          <span><kbd>Enter</kbd> {t('git', 'go')}</span>
          <span className="sprv">{t('Arama yalnızca tarayıcında yapılır', 'Search runs only in your browser')}</span>
        </div>
      </div>
    </div>,
    document.body,
  );
}
