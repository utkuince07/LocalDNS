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

// Belirme: .rv grupları ekrana girince bir kez görünür (yalnızca fareli cihazlarda CSS ile; bkz. site.css)
export function useReveal() {
  useEffect(() => {
    const els = [...document.querySelectorAll('.rv')];
    if (!('IntersectionObserver' in window)) { els.forEach((e) => e.classList.add('in')); return undefined; }
    const io = new IntersectionObserver((es) => es.forEach((e) => { if (e.isIntersecting) { e.target.classList.add('in'); io.unobserve(e.target); } }), { rootMargin: '0px 0px -8% 0px' });
    els.forEach((e) => io.observe(e));
    return () => io.disconnect();
  }, []);
}

export default function App() {
  const demo = useAppDemo(); // canlı demo: pencere, durum kartları ve tepsi menüsü aynı durumu paylaşır
  useReveal();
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
