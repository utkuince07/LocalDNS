import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import Search from './Search.jsx';
import { APP, NAV, goInstall, myDownload } from '../data.js';
import { LANGS, lang, setLang, t } from '../i18n.js';

export const GitHubMark = ({ size = 18 }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
    <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z" />
  </svg>
);

export const Mark = ({ size = 19 }) => <span className="mark"><Icon name="node" size={size} strokeWidth={2.2} /></span>;

// Tema: varsayılan koyu; açık tema yalnızca bu düğmeyle seçilir ve hatırlanır.
// Destekleyen tarayıcılarda yeni tema düğmeden daire olarak yayılır (View Transitions).
// Simge CSS ile data-theme'e göre değişir; böylece geçiş anında DOM hazırdır (flushSync gerekmez).
export function useTheme() {
  const [light, setLight] = useState(() => document.documentElement.dataset.theme === 'light');
  const toggle = (e) => {
    const next = !light;
    const apply = () => {
      if (next) document.documentElement.dataset.theme = 'light';
      else delete document.documentElement.dataset.theme;
      document.querySelector('meta[name=theme-color]')?.setAttribute('content', next ? '#f6f8fc' : '#060a14');
      try { localStorage.setItem('ld.theme', next ? 'light' : 'dark'); } catch { /* gizli pencere */ }
      setLight(next);
    };
    const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!document.startViewTransition || calm || !e?.currentTarget) { apply(); return; }
    const r = e.currentTarget.getBoundingClientRect();
    const x = r.left + r.width / 2; const y = r.top + r.height / 2;
    const end = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
    const vt = document.startViewTransition(apply);
    vt.ready.then(() => {
      document.documentElement.animate({ clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${end}px at ${x}px ${y}px)`] },
        { duration: 650, easing: 'cubic-bezier(.22,1,.36,1)', pseudoElement: '::view-transition-new(root)' });
    }).catch(() => {});
  };
  return [light, toggle];
}

// Menüde etkin bölümün altındaki çizgi bağlantıdan bağlantıya kayar (yalnızca transform)
function useIndicator(boxRef, active) {
  useLayoutEffect(() => {
    const place = () => {
      const ind = boxRef.current?.querySelector('.nind');
      const a = boxRef.current?.querySelector('a.on');
      if (!ind) return;
      if (!a || !a.offsetWidth) { ind.style.opacity = '0'; return; }
      const w = a.offsetWidth - 26;
      const first = ind.style.opacity !== '1';
      if (first) ind.style.transition = 'none';
      ind.style.transform = `translateX(${a.offsetLeft + 13}px) scaleX(${w / 100})`;
      ind.style.opacity = '1';
      if (first) { void ind.offsetWidth; ind.style.transition = ''; }
    };
    place();
    window.addEventListener('resize', place);
    document.fonts?.ready.then(place);
    return () => window.removeEventListener('resize', place);
  }, [boxRef, active]);
}

// Menü. home=false: alt sayfalarda (yenilikler) bağlantılar ana sayfaya gider.
export default function Nav({ home = true }) {
  const [active, setActive] = useState('');
  const [open, setOpen] = useState(false);
  const [srch, setSrch] = useState(false);
  const [hid, setHid] = useState(false);
  const [light, toggleTheme] = useTheme();
  const dl = myDownload();
  const base = home ? '' : './';
  const panelRef = useRef(null);
  const toggleBtnRef = useRef(null);
  const linksRef = useRef(null);
  useIndicator(linksRef, active);

  // Ctrl+K / ⌘K ya da yazı alanında değilken "/" aramayı açar
  useEffect(() => {
    const onKey = (e) => {
      const typing = /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName) || e.target.isContentEditable;
      if ((e.key === 'k' || e.key === 'K') && (e.ctrlKey || e.metaKey)) { e.preventDefault(); setSrch((s) => !s); } else if (e.key === '/' && !typing) { e.preventDefault(); setSrch(true); }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, []);

  // görünen bölümü menüde işaretle
  useEffect(() => {
    if (!home) return undefined;
    const els = NAV.map((n) => document.getElementById(n.id)).filter(Boolean);
    const io = new IntersectionObserver((entries) => {
      entries.forEach((e) => { if (e.isIntersecting) setActive(e.target.id); });
    }, { rootMargin: '-45% 0px -50% 0px' });
    els.forEach((el) => io.observe(el));
    return () => io.disconnect();
  }, [home]);

  // aşağı kaydırırken menü gizlenir, yukarı kaydırınca geri gelir; en üste yakınken işaret kalkar
  useEffect(() => {
    let last = window.scrollY;
    const onScroll = () => {
      const y = window.scrollY;
      if (y < 300) setActive('');
      if (Math.abs(y - last) < 8) return;
      setHid(y > last && y > 240);
      last = y;
    };
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  // mobil menü: Escape ile kapanır, odak menü içinde kalır
  useEffect(() => {
    if (!open) return undefined;
    panelRef.current?.querySelector('a')?.focus();
    const onKey = (e) => {
      if (e.key === 'Escape') { setOpen(false); toggleBtnRef.current?.focus(); }
      if (e.key === 'Tab' && panelRef.current) {
        const items = [...panelRef.current.querySelectorAll('a,button'), toggleBtnRef.current];
        const i = items.indexOf(document.activeElement);
        if (e.shiftKey && i <= 0) { e.preventDefault(); items[items.length - 1].focus(); } else if (!e.shiftKey && i === items.length - 1) { e.preventDefault(); items[0].focus(); }
      }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [open]);

  // İndir: ana sayfada kurulum bölümüne iner ve ziyaretçinin sistemini seçer
  const download = (e) => {
    setOpen(false);
    if (!home) return;
    e.preventDefault();
    goInstall(dl.os === 'ios' ? null : dl.os);
  };

  const langSw = (
    <div className="lsw" role="group" aria-label={t('Dil', 'Language')}>
      {LANGS.map(([id]) => (
        <button key={id} lang={id} aria-pressed={lang === id} onClick={() => lang !== id && setLang(id)}
          aria-label={id === 'en' ? 'English' : 'Türkçe'}>{id.toUpperCase()}</button>
      ))}
    </div>
  );

  return (
    <nav className={`nav ${hid && !open ? 'hid' : ''}`} aria-label={t('Ana menü', 'Main menu')}>
      <div className="container">
        <div className="nav-in">
          <a className="brand" href={`${base}#top`}><Mark />LocalDNS</a>
          <div className="nlinks" ref={linksRef}>
            <span className="nind" aria-hidden="true" />
            {NAV.map((n) => <a key={n.id} href={`${base}#${n.id}`} className={active === n.id ? 'on' : ''}>{n.label}</a>)}
            {!home && <a href="yenilikler.html" className="on" aria-current="page">{t('Yenilikler', "What's new")}</a>}
          </div>
          <div className="nact">
            <button className="ibtn sbtn" onClick={() => { setOpen(false); setSrch(true); }} aria-label={t('Sitede ara', 'Search the site')} title={t('Ara (Ctrl+K)', 'Search (Ctrl+K)')} aria-haspopup="dialog">
              <Icon name="search" size={18} /><span className="sk"><kbd>{/Mac|iPhone|iPad/.test(navigator.userAgent) ? '⌘K' : 'Ctrl K'}</kbd></span>
            </button>
            <button className="ibtn" onClick={toggleTheme} aria-pressed={light}
              aria-label={light ? t('Koyu temaya geç', 'Switch to dark theme') : t('Açık temaya geç', 'Switch to light theme')} title={light ? t('Koyu tema', 'Dark theme') : t('Açık tema', 'Light theme')}>
              <Icon name="sun" size={18} className="th-sun" /><Icon name="moon" size={18} className="th-moon" />
            </button>
            {langSw}
            {APP.github && <a className="ibtn gh" href={APP.github} aria-label={t("GitHub'da kaynak kodu", 'Source code on GitHub')} title="GitHub"><GitHubMark /></a>}
            <a className="btn btn-p btn-sm dlb" href={`${base}#kurulum`} onClick={download}><Icon name="down" size={17} />{t('İndir', 'Download')}</a>
            <button ref={toggleBtnRef} className="ibtn burger" aria-expanded={open} aria-controls="mpanel"
              aria-label={open ? t('Menüyü kapat', 'Close menu') : t('Menüyü aç', 'Open menu')} onClick={() => setOpen((o) => !o)}>
              <Icon name={open ? 'close' : 'menu'} size={20} />
            </button>
          </div>
        </div>
        {open && (
          <div id="mpanel" ref={panelRef} className="mpanel">
            {NAV.map((n) => <a key={n.id} href={`${base}#${n.id}`} onClick={() => setOpen(false)}>{n.label}</a>)}
            <a href={`${base}#kurulum`} onClick={download}>{t('İndir', 'Download')}</a>
            <a href="yenilikler.html">{t('Yenilikler', "What's new")}</a>
            {APP.github && <a href={APP.github}>GitHub</a>}
            <div className="mrow">{langSw}</div>
          </div>
        )}
      </div>
      <Search home={home} open={srch} onClose={() => setSrch(false)} />
    </nav>
  );
}
