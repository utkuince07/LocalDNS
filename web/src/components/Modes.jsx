import Icon from './Icons.jsx';
import { MODES } from '../data.js';

export default function Modes() {
  return (
    <section className="band" id="modlar">
      <div className="wrap">
        <h2>Üç mod, sen seçersin</h2>
        <p className="lead mt">Her mod yalnızca kendi adreslerini yönlendirir. Son seçtiğin mod ve eklediğin adresler hatırlanır.</p>
        <div className="grid3">
          {MODES.map((m) => (
            <article className="card lift" key={m.id}>
              <div className="cic"><Icon name={m.icon} size={22} /></div>
              <h3>{m.name}</h3>
              <p>{m.lead}</p>
              <ul>{m.points.map((p) => <li key={p}>{p}</li>)}</ul>
              <span className="tag">{m.tag}</span>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
