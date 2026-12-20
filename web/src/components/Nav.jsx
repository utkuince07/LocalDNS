import { useEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import { APP, NAV, goInstall, myDownload } from '../data.js';
import { LANGS, lang, setLang, t } from '../i18n.js';

export const GitHubMark = ({ size = 18 }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
    <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z" />
  </svg>
);

export function useTheme() {
  const [dark, setDark] = useState(() => document.documentElement.dataset.theme === 'dark');
  const toggle = () => {
    const next = !dark;
    setDark(next);
    if (next) document.documentElement.dataset.theme = 'dark';
    else delete document.documentElement.dataset.theme;
    document.querySelector('meta[name=theme-color]')?.setAttribute('content', next ? '#0e0e0e' : '#f4f4f4');
    try { localStorage.setItem('ld.theme', next ? 'dark' : 'light'); } catch { /* gizli pencere */ }
  };
  return [dark, toggle];
}

// Üst çubuk: kaydırınca buzlu cama döner. home=false: alt sayfalarda bağlantılar ana sayfaya gider.
export default function Nav({ home = true }) {
  const [active, setActive] = useState('');
  const [open, setOpen] = useState(false);
  const [scrolled, setScrolled] = useState(false);
  const [dark, toggleTheme] = useTheme();
  const dl = myDownload();
  const other = LANGS.find(([id]) => id !== lang);
  const base = home ? '' : './';
  const panel = useRef(null);
  const toggleBtn = useRef(null);

  useEffect(() => {
    const on = () => setScrolled(window.scrollY > 8);
    on();
    window.addEventListener('scroll', on, { passive: true });
    return () => window.removeEventListener('scroll', on);
  }, []);

  // görünen bölümü menüde işaretle
  useEffect(() => {
    if (!home) return undefined;
    const els = NAV.map((n) => document.getElementById(n.id)).filter(Boolean);
    const io = new IntersectionObserver((entries) => {
      entries.forEach((e) => { if (e.isIntersecting) setActive(e.target.id); });
    }, { rootMargin: '-40% 0px -55% 0px' });
    els.forEach((el) => io.observe(el));
    const top = () => { if (window.scrollY < 300) setActive(''); };
    window.addEventListener('scroll', top, { passive: true });
    return () => { io.disconnect(); window.removeEventListener('scroll', top); };
  }, [home]);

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
    <header className={`top ${scrolled || open ? 'scrolled' : ''}`}>
      <nav className="wrap top-in" aria-label={t('Ana menü', 'Main menu')}>
        <a className="brand" href={`${base}#top`}><span className="orb"><Icon name="node" size={15} strokeWidth={2.4} /></span>LocalDNS</a>
        <div className="links">
          {NAV.map((n) => <a key={n.id} href={`${base}#${n.id}`} className={active === n.id ? 'on' : ''}>{n.label}</a>)}
          <a href="yenilikler.html" className={home ? '' : 'on'}>{t('Yenilikler', "What's new")}</a>
        </div>
        <div className="top-act">
          {APP.github && <a className="pbtn round hide-s" href={APP.github} aria-label={t("GitHub'da kaynak kodu", 'Source code on GitHub')} title="GitHub"><GitHubMark size={16} /></a>}
          <button className="pbtn round" onClick={toggleTheme} aria-pressed={dark}
            aria-label={dark ? t('Açık temaya geç', 'Switch to light theme') : t('Koyu temaya geç', 'Switch to dark theme')} title={dark ? t('Açık tema', 'Light theme') : t('Koyu tema', 'Dark theme')}>
            <Icon name={dark ? 'sun' : 'moon'} size={16} />
          </button>
          <button className="pbtn" onClick={() => setLang(other[0])} lang={other[0]}
            aria-label={other[0] === 'en' ? 'Switch to English' : 'Türkçeye geç'} title={other[1]}>
            <Icon name="globe" size={15} />{lang.toUpperCase()}
          </button>
          <a className="btn btn-ink btn-sm hide-s" href={`${base}#kurulum`} onClick={download}><Icon name="down" size={15} />{t('İndir', 'Download')}</a>
          <button ref={toggleBtn} className="pbtn round burger" aria-expanded={open} aria-controls="msheet"
            aria-label={open ? t('Menüyü kapat', 'Close menu') : t('Menüyü aç', 'Open menu')} onClick={() => setOpen((o) => !o)}>
            <Icon name={open ? 'close' : 'menu'} size={17} />
          </button>
        </div>
      </nav>
      {open && (
        <div id="msheet" ref={panel} className="sheet">
          {NAV.map((n) => <a key={n.id} href={`${base}#${n.id}`} className={active === n.id ? 'on' : ''} onClick={() => setOpen(false)}>{n.label}</a>)}
          <a href="yenilikler.html">{t('Yenilikler', "What's new")}</a>
          {APP.github && <a href={APP.github}>GitHub</a>}
          <a className="btn btn-ink btn-lg" href={`${base}#kurulum`} onClick={download}><Icon name="down" size={17} />{t('İndir', 'Download')}</a>
        </div>
      )}
    </header>
  );
}
