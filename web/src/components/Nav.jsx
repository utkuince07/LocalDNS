import { useEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import Search from './Search.jsx';
import { NAV, goInstall, myDownload } from '../data.js';
import { LANGS, lang, setLang, t } from '../i18n.js';

// home: ana sayfa (bölüm izleme açık). Yenilikler sayfasında aynı çubuk ana sayfanın bölümlerine götürür.
export default function Nav({ home = true }) {
  const base = home ? '' : './';
  const [active, setActive] = useState('');
  const [open, setOpen] = useState(false);
  // üzerine gelinen (ya da klavyeyle seçilen) simgenin sırası; -1: hiçbiri
  const [hov, setHov] = useState(-1);
  // etiketin son gösterdiği simge: kaybolurken yerinde kalır, yeniden belirince oradan kayar
  const [tip, setTip] = useState(0);
  const enter = (i) => { setHov(i); setTip(i); };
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
      document.querySelector('meta[name=theme-color]')?.setAttribute('content', next ? '#1d43ee' : '#1c3bd6');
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
  const navRef = useRef(null);
  const toggleBtnRef = useRef(null);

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

  // çubuk her ekranda sabit durur; yalnızca sayfanın en başında saydam, kaydırınca cama dönüşür
  useEffect(() => {
    const onScroll = () => setAtTop(window.scrollY < 8);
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

  const ai = home && atTop ? -1 : NAV.findIndex((n) => n.id === active); // sayfanın başında hiçbir bölüm işaretli değil

  // her bağlantının ortası (px): kayan hap / çizgi ve ad etiketi buraya gider. Geniş ekranda bağlantılar yazılı
  // olduğundan genişlikleri farklıdır; ölçüm pencere ya da dil değişince yenilenir.
  const linksRef = useRef(null);
  const [mid, setMid] = useState(() => NAV.map((_, i) => i * 40 + 18));
  useEffect(() => {
    const box = linksRef.current;
    // telefonda bağlantılar gizlidir (ölçülecek bir şey yok); ölçüm sayfa çizildikten sonra yapılır
    if (!box || !('ResizeObserver' in window)) return undefined;
    const measure = () => {
      if (!box.offsetParent) return;
      const a = [...box.querySelectorAll('.nl')].map((el) => el.offsetLeft + el.offsetWidth / 2);
      if (a.length) setMid((old) => (old.length === a.length && old.every((v, i) => v === a[i]) ? old : a));
    };
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(box);
    return () => ro.disconnect();
  }, []);

  // liquid glass: camın üstündeki parlama imleci izler (yalnızca fareli cihazda; React'e uğramaz, rAF ile tek yazma)
  useEffect(() => {
    const el = navRef.current;
    if (!el || !window.matchMedia('(hover: hover) and (pointer: fine)').matches) return undefined;
    let raf = 0;
    let x = 0;
    const move = (e) => {
      x = e.clientX - el.getBoundingClientRect().left;
      if (!raf) raf = requestAnimationFrame(() => { raf = 0; el.style.setProperty('--nx', `${x}px`); });
    };
    el.addEventListener('pointermove', move, { passive: true });
    return () => { el.removeEventListener('pointermove', move); cancelAnimationFrame(raf); };
  }, []);

  return (
    <nav ref={navRef} className={`nav ${open ? 'open' : ''} ${atTop ? 'attop' : ''}`} aria-label={t('Ana menü', 'Main menu')}>
      <span className="nbgw" aria-hidden="true"><span className="nbg" /></span>
      <span className="nshine" aria-hidden="true" />
      <span className="nprog" aria-hidden="true" />
      <div className="wrap navin">
        <a className="brand" href={home ? '#top' : './'}><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span>LocalDNS</a>
        {/* masaüstünde simgeli bağlantılar. Etkin bölümün altındaki hap, üzerine gelinen simgenin vurgusu ve
            ad etiketi tek parça öğelerdir: simgeler arasında kayarak geçer (yalnızca transform / opacity). */}
        {/* fare çubuktan çıkınca / odak gruptan ayrılınca vurgu kapanır; bağlantıların kendisi zaten etkileşimli */}
        {/* eslint-disable-next-line jsx-a11y-x/no-static-element-interactions */}
        <div className={`links ${ai >= 0 ? 'has-a' : ''} ${hov >= 0 ? 'has-h' : ''}`} ref={linksRef}
          style={{ '--ax': mid[Math.max(ai, 0)], '--hx': mid[tip] }}
          onPointerLeave={() => setHov(-1)} onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget)) setHov(-1); }}>
          <span className="nind" aria-hidden="true"><i key={ai} /></span>
          <span className="nhov" aria-hidden="true"><i key={tip} /></span>
          {NAV.map((n, i) => (
            <a key={n.id} href={`${base}#${n.id}`} className={`nl ni-${n.icon} ${i === ai ? 'on' : ''}`} aria-label={n.label}
              aria-current={i === ai ? 'location' : undefined} onPointerEnter={() => enter(i)} onFocus={() => enter(i)}>
              <Icon name={n.icon} size={19} /><span className="nlt">{n.label}</span>
            </a>
          ))}
          <span className="ntip" aria-hidden="true"><span>{NAV[tip].label}</span></span>
        </div>
        <Search home={home} />
        <button className="themeb tbtn" onClick={toggleTheme} aria-pressed={light}
          aria-label={light ? t('Koyu tema', 'Dark theme') : t('Açık tema', 'Light theme')}>
          <Icon name="sun" size={20} className="thi-sun" /><Icon name="moon" size={20} className="thi-moon" />
          <span className="tip" aria-hidden="true">{light ? t('Koyu tema', 'Dark theme') : t('Açık tema', 'Light theme')}</span>
        </button>
        <button className="themeb langb" onClick={() => setLang(other[0])} lang={other[0]}
          aria-label={`${lang.toUpperCase()}: ${other[0] === 'en' ? 'Switch to English' : 'Türkçeye geç'}`} >
          <Icon name="globe" size={18} /><span>{lang.toUpperCase()}</span><span className="tip" aria-hidden="true">{other[1]}</span>
        </button>
        <a className="btn sm" href={`${base}#kurulum`} onClick={(e) => { if (!home) return; e.preventDefault(); goInstall(dl.os); }} title={t('Kurulum ve indirme', 'Install and download')}><Icon name="down" size={18} />{t('İndir', <><span className="wide">Download</span><span className="narrow">Get</span></>)}</a>
        <button ref={toggleBtnRef} className="burger" aria-expanded={open} aria-controls="mmenu"
          aria-label={open ? t('Menüyü kapat', 'Close menu') : t('Menüyü aç', 'Open menu')} onClick={() => setOpen((o) => !o)}>
          <span className="bmi" aria-hidden="true"><i /><i /><i /></span>
        </button>
      </div>
      <div id="mmenu" ref={panelRef} className="mmenu" hidden={!open}>
        {NAV.map((n, i) => <a key={n.id} href={`${base}#${n.id}`} style={{ '--k': i }} onClick={() => setOpen(false)}>{n.label}</a>)}
        <a href={home ? '#top' : './'} className="mlang" style={{ '--k': NAV.length }} lang={other[0]} onClick={(e) => { e.preventDefault(); setLang(other[0]); }}>
          <Icon name="globe" size={18} />{other[1]}
        </a>
        {/* dar ekranda tema düğmesi menüde: çubukta arama, İndir ve menü düğmesine yer kalır */}
        <button type="button" className="mtheme" style={{ '--k': NAV.length + 1 }} onClick={toggleTheme} aria-pressed={light}>
          <Icon name="sun" size={18} className="thi-sun" /><Icon name="moon" size={18} className="thi-moon" />{light ? t('Koyu tema', 'Dark theme') : t('Açık tema', 'Light theme')}
        </button>
      </div>
    </nav>
  );
}
