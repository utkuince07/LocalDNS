import Icon from './Icons.jsx';
import { APP, NAV } from '../data.js';

export default function Footer() {
  return (
    <footer className="foot">
      <div className="wrap footin">
        <a className="brand" href="#top"><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span>LocalDNS</a>
        {NAV.map((n) => <a key={n.id} href={`#${n.id}`}>{n.label}</a>)}
        {APP.github && <a href={APP.github}>GitHub</a>}
        {APP.discuss && <a href={APP.discuss}>Soru sor</a>}
        {APP.issue && <a href={APP.issue}>Sorun bildir</a>}
        <a href="gizlilik.html">Gizlilik</a>
        <span>Pencere için <a href="https://tauri.app">Tauri</a> kullanır.</span>
      </div>
    </footer>
  );
}
