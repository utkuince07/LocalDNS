import Icon from './Icons.jsx';
import { MODES } from '../data.js';

export default function Modes() {
  return (
    <section className="band deep" id="modlar">
      <div className="wrap">
        <div className="shead">
          <h2>Tek düğme: Discord da, engelli siteler de</h2>
          <p className="lead">Windows'ta mod seçmek yok: bağlanınca ikisi birlikte açılır. Yönetici izni ister ve kesince her şeyi geri alır.</p>
        </div>
        <div className="modes2">
          {MODES.map((m) => (
            <article className={`mode m-${m.id}`} key={m.id}>
              <div className="mtop"><span className="mic"><Icon name={m.icon} size={26} /></span><h3>{m.name}</h3></div>
              <p className="ml">{m.lead}</p>
              <ul>{m.points.map((p) => <li key={p}><Icon name={p.startsWith('IP') ? 'block' : 'check'} size={18} />{p}</li>)}</ul>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
