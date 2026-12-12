import Icon from './Icons.jsx';
import { APP } from '../data.js';

export default function Cta() {
  return (
    <section className="band cta">
      <div className="wrap ctain">
        <div><h2>Bir dakikada hazır.</h2><p>Tek dosya, kurulum yok. Bağlantıyı kesince bilgisayarın eski hâline döner.</p></div>
        <div className="dlrow">
          <a className="btn big dark" href={APP.file} download><Icon name="down" />Windows</a>
          <a className="btn big dark" href={APP.apk} download><Icon name="phone" />Android</a>
          <a className="btn big dark" href={APP.linux} download><Icon name="pc" />Linux</a>
        </div>
      </div>
    </section>
  );
}
