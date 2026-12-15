import { useEffect, useRef, useState } from 'react';
import Icon from './Icons.jsx';
import { NAV, goInstall, myDownload } from '../data.js';

export default function Nav() {
  const [active, setActive] = useState('');
  const [open, setOpen] = useState(false);
  const [hid, setHid] = useState(false);
  const [light, setLight] = useState(() => document.documentElement.dataset.theme === 'light');
  const toggleTheme = () => {
    const next = !light;
    setLight(next);
    if (next) document.documentElement.dataset.theme = 'light';
    else delete document.documentElement.dataset.theme;
    document.querySelector('meta[name=theme-color]')?.setAttribute('content', next ? '#eef7f5' : '#061b1c');
    try { localStorage.setItem('ld.theme', next ? 'light' : 'dark'); } catch { /* gizli pencere */ }
  };
  const dl = myDownload();
  const panel = useRef(null);
  const toggleBtn = useRef(null);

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
    const first = panel.current?.querySelector('a');
    first?.focus();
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

  return (
    <nav className={`nav ${open ? 'open' : ''} ${hid && !open ? 'hid' : ''}`} aria-label="Ana menü">
      <div className="wrap navin">
        <a className="brand" href="#top"><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span>LocalDNS</a>
        <div className="links">
          {NAV.map((n) => <a key={n.id} href={`#${n.id}`} className={active === n.id ? 'on' : ''}>{n.label}</a>)}
        </div>
        <button className="themeb" onClick={toggleTheme} aria-pressed={light}
          aria-label={light ? 'Koyu temaya geç' : 'Açık temaya geç'} title={light ? 'Koyu tema' : 'Açık tema'}>
          <Icon name={light ? 'moon' : 'sun'} size={20} />
        </button>
        <a className="btn sm" href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(dl.os); }} title="Kurulum ve indirme"><Icon name="down" size={18} />İndir</a>
        <button ref={toggleBtn} className="burger" aria-expanded={open} aria-controls="mmenu"
          aria-label={open ? 'Menüyü kapat' : 'Menüyü aç'} onClick={() => setOpen((o) => !o)}>
          <Icon name={open ? 'close' : 'menu'} size={22} />
        </button>
      </div>
      <div id="mmenu" ref={panel} className="mmenu" hidden={!open}>
        {NAV.map((n) => <a key={n.id} href={`#${n.id}`} onClick={() => setOpen(false)}>{n.label}</a>)}
      </div>
    </nav>
  );
}
