import { useEffect } from 'react';
import Backdrop from './components/Backdrop.jsx';
import Nav from './components/Nav.jsx';
import Hero from './components/Hero.jsx';
import How from './components/How.jsx';
import Demo from './components/Demo.jsx';
import Features from './components/Features.jsx';
import Transparency from './components/Transparency.jsx';
import Install from './components/Install.jsx';
import Faq from './components/Faq.jsx';
import Footer from './components/Footer.jsx';
import { resumePending } from './components/Search.jsx';
import { useAppDemo } from './useAppDemo.js';
import { t } from './i18n.js';

// Ekranda görünmeyen bölümlerdeki sürekli canlandırmalar (paket sahnesi, demo halkası) durur
function usePauseOffscreen() {
  useEffect(() => {
    if (!('IntersectionObserver' in window)) return undefined;
    const io = new IntersectionObserver((entries) => {
      for (const e of entries) e.target.classList.toggle('off', !e.isIntersecting);
    }, { rootMargin: '120px 0px' });
    document.querySelectorAll('main section').forEach((el) => io.observe(el));
    return () => io.disconnect();
  }, []);
}

export default function App() {
  usePauseOffscreen();
  useEffect(resumePending, []); // Yenilikler sayfasındaki aramadan gelindiyse sonuca git
  const demo = useAppDemo(); // canlı demo durumu: pencere ve tepsi menüsü aynı durumu paylaşır
  return (
    <>
      <Backdrop />
      <div className="sprog" aria-hidden="true" />
      <a className="skip" href="#icerik">{t('İçeriğe geç', 'Skip to content')}</a>
      <Nav />
      <main id="icerik">
        <Hero demo={demo} />
        <How />
        <Demo demo={demo} />
        <Features />
        <Transparency />
        <Install />
        <Faq />
      </main>
      <Footer />
    </>
  );
}
