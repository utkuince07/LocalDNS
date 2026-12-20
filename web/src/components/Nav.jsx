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

export function useTheme() {
  const [light, setLight] = useState(() => document.documentElement.dataset.theme === 'light');
  // Tema değişimi düğmeden yayılan bir daire gibi açılır (View Transitions destekleyen tarayıcılarda).
  const toggle = (e) => {
    const next = !light;
    const apply = () => {
      if (next) document.documentElement.dataset.theme = 'light';
      else delete document.documentElement.dataset.theme;
      document.querySelector('meta[name=theme-color]')?.setAttribute('content', next ? '#f3f8f7' : '#05090a');
    };
    setLight(next);
    try { localStorage.setItem('ld.theme', next ? 'light' : 'dark'); } catch { /* gizli pencere */ }
    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!document.startViewTransition || still) { apply(); return; }
    let x = innerWidth - 60; let y = 40;
    const r = e?.currentTarget?.getBoundingClientRect?.();
    if (r) { x = r.left + r.width / 2; y = r.top + r.height / 2; }
    const end = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
    const vt = document.startViewTransition(apply);
    vt.ready.then(() => {
      document.documentElement.animate(
        { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${end}px at ${x}px ${y}px)`] },
        { duration: 700, easing: 'cubic-bezier(.2,.7,.2,1)', pseudoElement: '::view-transition-new(root)' },
      );
    }).catch(() => {});
  };
  return [light, toggle];
}

// Yüzen cam menü. home=false: alt sayfalarda (yenilikler) bağlantılar ana sayfaya gider.
export default function Nav({ home = true }) {
  const [active, setActive] = useState('');
  const [open, setOpen] = useState(false);
  const [srch, setSrch] = useState(false);
  // Ctrl+K / ⌘K ya da yazı alanında değilken "/" aramayı açar
  useEffect(() => {
    const onKey = (e) => {
      const typing = /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName) || e.target.isContentEditable;
      if ((e.key === 'k' || e.key === 'K') && (e.ctrlKey || e.metaKey)) { e.preventDefault(); setSrch((s) => !s); } else if (e.key === '/' && !typing) { e.preventDefault(); setSrch(true); }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, []);
  const [hid, setHid] = useState(false);
  const [light, toggleTheme] = useTheme();
  const dl = myDownload();
  const other = LANGS.find(([id]) => id !== lang);
  const base = home ? '' : './';
  const panel = useRef(null);
  const toggleBtn = useRef(null);
  const links = useRef(null);

  // görünen bölümü menüde işaretle
  useEffect(() => {
    if (!home) return undefined;
    const els = NAV.map((n) => document.getElementById(n.id)).filter(Boolean);
    const io = new IntersectionObserver((entries) => {
      entries.forEach((e) => { if (e.isIntersecting) setActive(e.target.id); });
    }, { rootMargin: '-45% 0px -50% 0px' });
    els.forEach((el) => io.observe(el));
    const top = () => { if (window.scrollY < 200) setActive(''); };
    window.addEventListener('scroll', top, { passive: true });
    return () => { io.disconnect(); window.removeEventListener('scroll', top); };
  }, [home]);

  // seçili bölümün arkasında sıvı bir hap: gideceği yöndeki kenarı önden, öbür kenarı geriden gelir
  const [ind, setInd] = useState(null);
  useLayoutEffect(() => {
    const place = () => {
      const box = links.current;
      const a = box?.querySelector('a.on');
      if (!box || !a) { setInd((o) => (o ? { ...o, hide: true } : o)); return; }
      const l = a.offsetLeft;
      const r = box.clientWidth - (a.offsetLeft + a.offsetWidth);
      setInd((o) => ({ l, r, dir: o && !o.hide ? (l > o.l ? 'tr' : l < o.l ? 'tl' : o.dir) : 'none', hide: false }));
    };
    place();
    const ro = new ResizeObserver(place);
    if (links.current) ro.observe(links.current);
    return () => ro.disconnect();
  }, [active]);

  // telefonda aşağı kaydırırken menü gizlenir, yukarı kaydırınca geri gelir
  useEffect(() => {
    let last = window.scrollY;
    const onScroll = () => {
      const y = window.scrollY;
      if (Math.abs(y - last) < 8) return;
      setHid(y > last && y > 160);
      last = y;
    };
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  // mobil menü: Escape ile kapanır, odak menü içinde kalır
  useEffect(() => {
    if (!open) return undefined;
    panel.current?.querySelector('a')?.focus();
    const onKey = (e) => {
      if (e.key === 'Escape') { setOpen(false); toggleBtn.current?.focus(); }
      if (e.key === 'Tab' && panel.current) {
        const items = [...panel.current.querySelectorAll('a'), toggleBtn.current];
        const i = items.indexOf(document.activeElement);
        if (e.shiftKey && i <= 0) { e.preventDefault(); items[items.length - 1].focus(); }
        else if (!e.shiftKey && i === items.length - 1) { e.preventDefault(); items[0].focus(); }
      }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [open]);

  const download = (e) => {
    if (!home) return;
    e.preventDefault();
    setOpen(false);
    goInstall(dl.os);
  };

  return (
    <nav className={`nav glass ${hid && !open ? 'hid' : ''}`} aria-label={t('Ana menü', 'Main menu')}>
      <span className="nprog" aria-hidden="true" />
      <div className="nav-in">
        <a className="brand" href={`${base}#top`}><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span><span className="bname">LocalDNS</span></a>
        <div className="links" ref={links}>
          {ind && <span className={`lind ${ind.dir} ${ind.hide ? 'hide' : ''}`} aria-hidden="true" style={{ left: ind.l, right: ind.r }} />}
          {NAV.map((n) => <a key={n.id} href={`${base}#${n.id}`} className={active === n.id ? 'on' : ''}>{n.label}</a>)}
          {!home && <a href="yenilikler.html" className="on">{t('Yenilikler', "What's new")}</a>}
        </div>
        <div className="nav-act">
          <button className="iconbtn sbtn" onClick={() => { setOpen(false); setSrch(true); }} aria-label={t('Sitede ara', 'Search the site')} title={t('Ara (Ctrl+K)', 'Search (Ctrl+K)')} aria-haspopup="dialog">
            <Icon name="search" size={19} /><span className="sk">{t('Ara', 'Search')}<kbd>{/Mac|iPhone|iPad/.test(navigator.userAgent) ? '⌘K' : 'Ctrl K'}</kbd></span>
          </button>
          {APP.github && <a className="iconbtn gh" href={APP.github} aria-label={t("GitHub'da kaynak kodu", 'Source code on GitHub')} title="GitHub"><GitHubMark /></a>}
          <button className="iconbtn" onClick={toggleTheme} aria-pressed={light}
            aria-label={light ? t('Koyu temaya geç', 'Switch to dark theme') : t('Açık temaya geç', 'Switch to light theme')} title={light ? t('Koyu tema', 'Dark theme') : t('Açık tema', 'Light theme')}>
            <Icon name={light ? 'moon' : 'sun'} size={19} />
          </button>
          <button className="iconbtn langb" onClick={() => setLang(other[0])} lang={other[0]}
            aria-label={other[0] === 'en' ? 'Switch to English' : 'Türkçeye geç'} title={other[1]}>
            <Icon name="globe" size={18} /><span>{lang.toUpperCase()}</span>
          </button>
          <a className="btn btn-primary btn-sm" href={`${base}#kurulum`} onClick={download} aria-label={t('İndir', 'Download')}><Icon name="down" size={17} /><span className="dlt">{t('İndir', 'Download')}</span></a>
          <button ref={toggleBtn} className="iconbtn burger" aria-expanded={open} aria-controls="mpanel"
            aria-label={open ? t('Menüyü kapat', 'Close menu') : t('Menüyü aç', 'Open menu')} onClick={() => setOpen((o) => !o)}>
            <Icon name={open ? 'close' : 'menu'} size={22} />
          </button>
        </div>
      </div>
      {open && (
        <div id="mpanel" ref={panel} className="mpanel">
          {NAV.map((n) => <a key={n.id} href={`${base}#${n.id}`} onClick={() => setOpen(false)}>{n.label}</a>)}
          <a href="yenilikler.html">{t('Yenilikler', "What's new")}</a>
          {APP.github && <a href={APP.github}>GitHub</a>}
        </div>
      )}
      <Search home={home} open={srch} onClose={() => setSrch(false)} />
    </nav>
  );
}
