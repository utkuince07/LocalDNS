import Backdrop from './components/Backdrop.jsx';
import Nav from './components/Nav.jsx';
import Hero from './components/Hero.jsx';
import How from './components/How.jsx';
import Demo from './components/Demo.jsx';
import Modes from './components/Modes.jsx';
import SiteTest from './components/SiteTest.jsx';
import Adblock from './components/Adblock.jsx';
import Features from './components/Features.jsx';
import Voice from './components/Voice.jsx';
import Safety from './components/Safety.jsx';
import Transparency from './components/Transparency.jsx';
import Install from './components/Install.jsx';
import Faq from './components/Faq.jsx';
import Cta from './components/Cta.jsx';
import Footer from './components/Footer.jsx';
import { useAppDemo } from './useAppDemo.js';

export default function App() {
  const demo = useAppDemo(); // canlı demo durumu: pencere ve tepsi menüsü aynı durumu paylaşır
  return (
    <>
      <Backdrop />
      <a className="skip" href="#icerik">İçeriğe geç</a>
      <Nav />
      <main id="icerik">
        <Hero />
        <How />
        <Demo demo={demo} />
        <Modes />
        <SiteTest />
        <Adblock />
        <Features />
        <Voice />
        <Safety />
        <Transparency />
        <Install />
        <Faq />
        <Cta />
      </main>
      <Footer />
    </>
  );
}
