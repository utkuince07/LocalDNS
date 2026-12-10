import Nav from './components/Nav.jsx';
import Hero from './components/Hero.jsx';
import RouteDiagram from './components/RouteDiagram.jsx';
import Modes from './components/Modes.jsx';
import Voice from './components/Voice.jsx';
import Safety from './components/Safety.jsx';
import Install from './components/Install.jsx';
import Faq from './components/Faq.jsx';
import Cta from './components/Cta.jsx';
import Footer from './components/Footer.jsx';
import { useAppDemo } from './useAppDemo.js';

export default function App() {
  const demo = useAppDemo(); // canlı demo durumu: pencere ve tepsi menüsü aynı durumu paylaşır
  return (
    <>
      <a className="skip" href="#icerik">İçeriğe geç</a>
      <Nav />
      <main id="icerik">
        <Hero demo={demo} />
        <RouteDiagram />
        <Modes />
        <Voice />
        <Safety />
        <Install />
        <Faq />
        <Cta />
      </main>
      <Footer />
    </>
  );
}
