import Backdrop from './components/Backdrop.jsx';
import Nav from './components/Nav.jsx';
import Hero from './components/Hero.jsx';
import Proof from './components/Proof.jsx';
import How from './components/How.jsx';
import Features from './components/Features.jsx';
import Transparency from './components/Transparency.jsx';
import Install from './components/Install.jsx';
import Faq from './components/Faq.jsx';
import Final from './components/Final.jsx';
import Footer from './components/Footer.jsx';
import { useAppDemo } from './useAppDemo.js';
import { t } from './i18n.js';

export default function App() {
  const demo = useAppDemo(); // canlı demo: pencere, durum kartları ve tepsi menüsü aynı durumu paylaşır
  return (
    <>
      <Backdrop />
      <a className="skip" href="#icerik">{t('İçeriğe geç', 'Skip to content')}</a>
      <Nav />
      <main id="icerik">
        <Hero demo={demo} />
        <Proof />
        <How />
        <Features demo={demo} />
        <Transparency />
        <Install />
        <Faq />
        <Final />
      </main>
      <Footer />
    </>
  );
}
