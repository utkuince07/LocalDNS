import Backdrop from './components/Backdrop.jsx';
import Nav from './components/Nav.jsx';
import Hero from './components/Hero.jsx';
import Features from './components/Features.jsx';
import Guide from './components/Guide.jsx';
import Footer from './components/Footer.jsx';
import { useAppDemo } from './useAppDemo.js';
import { t } from './i18n.js';

export default function App() {
  const demo = useAppDemo(); // canlı demo: pencere, cam kartlar ve galeri aynı durumu paylaşır
  return (
    <>
      <Backdrop />
      <a className="skip" href="#icerik">{t('İçeriğe geç', 'Skip to content')}</a>
      <Nav />
      <main id="icerik">
        <Hero demo={demo} />
        <Features demo={demo} />
        <Guide />
      </main>
      <Footer />
    </>
  );
}
