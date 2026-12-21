import { useEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import Search from './Search.jsx';
import { NAV, goInstall, myDownload } from '../data.js';
import { LANGS, lang, setLang, t } from '../i18n.js';

export default function Nav() {
  const [active, setActive] = useState('');
  const [open, setOpen] = useState(false);
  const [hid, setHid] = useState(false);
  // sayfanın en başındayken çubuk saydam, kaydırınca cam çubuğa dönüşür
  const [atTop, setAtTop] = useState(() => window.scrollY < 8);
  const [light, setLight] = useState(() => document.documentElement.dataset.theme === 'light');
  // Tema değişir; destekleyen tarayıcıda yeni tema basılan düğmeden dairesel olarak yayılır.
  // DOM'daki değişiklik geçişin içinde eşzamanlı yapılır (simgeler CSS ile seçilir), React durumu ardından güncellenir.
  const toggleTheme = (e) => {
    const next = !light;
    const apply = () => {
      const root = document.documentElement;
      if (next) root.dataset.theme = 'light';
      else delete root.dataset.theme;
      document.querySelector('meta[name=theme-color]')?.setAttribute('content', next ? '#f6f8fc' : '#060a14');
    };
    try { localStorage.setItem('ld.theme', next ? 'light' : 'dark'); } catch { /* gizli pencere */ }
    setLight(next);
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!document.startViewTransition || reduce) { apply(); return; }
    const root = document.documentElement;
    const r = e?.currentTarget?.getBoundingClientRect();
    const x = r ? r.left + r.width / 2 : innerWidth / 2;
    const y = r ? r.top + r.height / 2 : 0;
    root.style.setProperty('--vx', `${x}px`);
    root.style.setProperty('--vy', `${y}px`);
    root.style.setProperty('--vr', `${Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y))}px`);
    root.classList.add('vt-theme');
    document.startViewTransition(apply).finished.finally(() => root.classList.remove('vt-theme'));
  };
  const dl = myDownload();
  const other = LANGS.find(([id]) => id !== lang);
  const panelRef = useRef(null);
  const toggleBtnRef = useRef(null);

  // görünen bölümü menüde işaretle
  useEffect(() => {
    const els = NAV.map((n) => document.getElementById(n.id)).filter(Boolean);
    const io = new IntersectionObserver((entries) => {
      entries.forEach((e) => { if (e.isIntersecting) setActive(e.target.id); });
    }, { rootMargin: '-45% 0px -50% 0px' });
    els.forEach((el) => io.observe(el));
    return () => io.disconnect();
  }, []);

  // telefonda aşağı kaydırırken menü çubuğu gizlenir, yukarı kaydırınca geri gelir (CSS yalnızca dar ekranda uygular)
  useEffect(() => {
    let last = window.scrollY;
    const onScroll = () => {
      const y = window.scrollY;
      setAtTop(y < 8);
      if (Math.abs(y - last) < 8) return;
      setHid(y > last && y > 140);
      last = y;
    };
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  // mobil menü: Escape ile kapanır, odak menü içinde kalır
  useEffect(() => {
    if (!open) return undefined;
    const first = panelRef.current?.querySelector('a');
    first?.focus();
    const onKey = (e) => {
      if (e.key === 'Escape') { setOpen(false); toggleBtnRef.current?.focus(); }
      if (e.key === 'Tab' && panelRef.current) {
        const items = [...panelRef.current.querySelectorAll('a, button')].filter((el) => el.offsetParent !== null).concat(toggleBtnRef.current);
        const i = items.indexOf(document.activeElement);
        if (e.shiftKey && i <= 0) { e.preventDefault(); items[items.length - 1].focus(); }
        else if (!e.shiftKey && i === items.length - 1) { e.preventDefault(); items[0].focus(); }
      }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [open]);

  return (
    <nav className={`nav ${open ? 'open' : ''} ${hid && !open ? 'hid' : ''} ${atTop ? 'attop' : ''}`} aria-label={t('Ana menü', 'Main menu')}>
      <span className="nbg" aria-hidden="true" />
      <div className="wrap navin">
        <a className="brand" href="#top"><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span>LocalDNS</a>
        <div className="links">
          {/* masaüstünde simgeli bağlantılar; adı üzerine gelince altta küçük bir etikette çıkar */}
          {NAV.map((n) => (
            <a key={n.id} href={`#${n.id}`} className={`nl ${active === n.id ? 'on' : ''}`} aria-current={active === n.id ? 'location' : undefined}>
              <Icon name={n.icon} size={19} /><span className="tip">{n.label}</span>
            </a>
          ))}
        </div>
        <Search />
        <button className="themeb tbtn" onClick={toggleTheme} aria-pressed={light}
          aria-label={light ? t('Koyu temaya geç', 'Switch to dark theme') : t('Açık temaya geç', 'Switch to light theme')}>
          <Icon name="sun" size={20} className="thi-sun" /><Icon name="moon" size={20} className="thi-moon" />
          <span className="tip" aria-hidden="true">{light ? t('Koyu tema', 'Dark theme') : t('Açık tema', 'Light theme')}</span>
        </button>
        <button className="themeb langb" onClick={() => setLang(other[0])} lang={other[0]}
          aria-label={other[0] === 'en' ? 'Switch to English' : 'Türkçeye geç'} >
          <Icon name="globe" size={18} /><span>{lang.toUpperCase()}</span><span className="tip" aria-hidden="true">{other[1]}</span>
        </button>
        <a className="btn sm" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(dl.os); }} title={t('Kurulum ve indirme', 'Install and download')}><Icon name="down" size={18} />{t('İndir', <><span className="wide">Download</span><span className="narrow">Get</span></>)}</a>
        <button ref={toggleBtnRef} className="burger" aria-expanded={open} aria-controls="mmenu"
          aria-label={open ? t('Menüyü kapat', 'Close menu') : t('Menüyü aç', 'Open menu')} onClick={() => setOpen((o) => !o)}>
          <Icon name={open ? 'close' : 'menu'} size={22} />
        </button>
      </div>
      <div id="mmenu" ref={panelRef} className="mmenu" hidden={!open}>
        {NAV.map((n) => <a key={n.id} href={`#${n.id}`} onClick={() => setOpen(false)}>{n.label}</a>)}
        <a href="#top" className="mlang" lang={other[0]} onClick={(e) => { e.preventDefault(); setLang(other[0]); }}>
          <Icon name="globe" size={18} />{other[1]}
        </a>
        {/* dar ekranda tema düğmesi menüde: çubukta arama, İndir ve menü düğmesine yer kalır */}
        <button type="button" className="mtheme" onClick={toggleTheme} aria-pressed={light}>
          <Icon name="sun" size={18} className="thi-sun" /><Icon name="moon" size={18} className="thi-moon" />{light ? t('Koyu tema', 'Dark theme') : t('Açık tema', 'Light theme')}
        </button>
      </div>
    </nav>
  );
}
