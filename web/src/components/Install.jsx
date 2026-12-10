import Icon from './Icons.jsx';
import { APP, ANDROID_INSTALL, INSTALL, REQS } from '../data.js';

export default function Install() {
  return (
    <section className="band alt" id="kurulum">
      <div className="wrap">
        <h2>Bir dakikada hazır</h2>
        <ol className="inst">
          {INSTALL.map((s, i) => (
            <li key={s.title}><span className="num">{i + 1}</span><h3>{s.title}</h3><p>{s.text}</p></li>
          ))}
        </ol>
        <div className="andr">
          <h3><Icon name="phone" size={20} />Android</h3>
          <ol>
            {ANDROID_INSTALL.map((s) => <li key={s.title}><b>{s.title}:</b> {s.text}</li>)}
          </ol>
          <a className="btn sm" href={APP.apk} download><Icon name="down" size={18} />LocalDNS.apk</a>
        </div>
        <div className="req">
          {REQS.map((r) => <span key={r}><Icon name="check" size={18} />{r}</span>)}
        </div>
      </div>
    </section>
  );
}
