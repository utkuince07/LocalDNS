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
import { useAppDemo } from './useAppDemo.js';

export default function App() {
  const demo = useAppDemo(); // canlı demo durumu: pencere ve tepsi menüsü aynı durumu paylaşır
  return (
    <>
      <Backdrop />
      <a className="skip" href="#icerik">İçeriğe geç</a>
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
