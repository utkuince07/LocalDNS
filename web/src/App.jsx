import { useEffect } from 'react';
import Nav from './components/Nav.jsx';
import Hero, { Platforms } from './components/Hero.jsx';
import Features from './components/Features.jsx';
import How from './components/How.jsx';
import Why from './components/Why.jsx';
import Transparency from './components/Transparency.jsx';
import Install from './components/Install.jsx';
import Faq from './components/Faq.jsx';
import Footer, { Cta } from './components/Footer.jsx';
import { useAppDemo } from './useAppDemo.js';
import { t } from './i18n.js';

// Belirme: .rv grupları ve .rvs kartları ekrana girince bir kez görünür (bkz. site.css HAREKET)
export function useReveal() {
  useEffect(() => {
    const els = [...document.querySelectorAll('.rv,.rvs')];
    if (!('IntersectionObserver' in window)) { els.forEach((e) => e.classList.add('in')); return undefined; }
    const io = new IntersectionObserver((es) => es.forEach((e) => { if (e.isIntersecting) { e.target.classList.add('in'); io.unobserve(e.target); } }), { rootMargin: '0px 0px -8% 0px' });
    els.forEach((e) => io.observe(e));
    return () => io.disconnect();
  }, []);
}

// Fareli cihazlarda .spot kartlarındaki ışık imleci izler: tek dinleyici, kare başına en fazla bir güncelleme
function useSpotlight() {
  useEffect(() => {
    if (!matchMedia('(hover:hover) and (pointer:fine)').matches) return undefined;
    let raf = 0; let ev = null;
    const apply = () => {
      raf = 0;
      const el = ev.target.closest?.('.spot');
      if (!el) return;
      const r = el.getBoundingClientRect();
      el.style.setProperty('--mx', `${Math.round(ev.clientX - r.left)}px`);
      el.style.setProperty('--my', `${Math.round(ev.clientY - r.top)}px`);
    };
    const onMove = (e) => { ev = e; if (!raf) raf = requestAnimationFrame(apply); };
    document.addEventListener('pointermove', onMove, { passive: true });
    return () => { document.removeEventListener('pointermove', onMove); cancelAnimationFrame(raf); };
  }, []);
}

// Hero ekrandan çıkınca süzülen kartlar ve arka plan ışığı durur (html.hoff)
function useHeroPause() {
  useEffect(() => {
    const hero = document.querySelector('.hero');
    if (!hero || !('IntersectionObserver' in window)) return undefined;
    const io = new IntersectionObserver(([e]) => document.documentElement.classList.toggle('hoff', !e.isIntersecting));
    io.observe(hero);
    return () => io.disconnect();
  }, []);
}

export default function App() {
  const demo = useAppDemo(); // canlı demo: pencere, durum kartları ve tepsi menüsü aynı durumu paylaşır
  useReveal();
  useSpotlight();
  useHeroPause();
  return (
    <>
      <div className="bgfx" aria-hidden="true" />
      <a className="skip" href="#icerik">{t('İçeriğe geç', 'Skip to content')}</a>
      <Nav />
      <main id="icerik">
        <Hero demo={demo} />
        <Platforms />
        <Features demo={demo} />
        <How />
        <Why />
        <Transparency />
        <Install />
        <Faq />
        <Cta />
      </main>
      <Footer />
    </>
  );
}
