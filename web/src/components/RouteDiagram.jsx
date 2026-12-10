import { useState } from 'react';
import Icon from './Icons.jsx';
import { STEPS } from '../data.js';

function Node({ icon, title, sub, chips, hot }) {
  return (
    <div className={`n ${hot ? 'hot' : ''}`}>
      <span className="ic"><Icon name={icon} size={22} /></span>
      <b>{title}</b>
      {sub && <small>{sub}</small>}
      {chips && <div className="chips">{chips.map((c) => <span key={c}>{c}</span>)}</div>}
    </div>
  );
}

// Paketler hat boyunca akar; LocalDNS kapalıyken Discord paketleri engele takılır.
function Wire({ flow, blocked }) {
  return (
    <div className={`wire ${flow ? 'flow' : ''} ${blocked ? 'blocked' : ''}`} aria-hidden="true">
      <i /><i /><i />
      {blocked && <span className="stop"><Icon name="block" size={18} /></span>}
    </div>
  );
}

export default function RouteDiagram() {
  const [on, setOn] = useState(true);
  return (
    <section className="band alt" id="nasil">
      <div className="wrap two">
        <div>
          <h2>Yalnızca gereken trafik değişir</h2>
          <p className="lead mt">Windows'a "şu adresleri LocalDNS'e sor" kuralı eklenir. Başka hiçbir programın DNS'i ya da bağlantısı değişmez.</p>
          <ol className="steps">
            {STEPS.map((s, i) => (
              <li key={s.title}><b>{i + 1}</b><div><h3>{s.title}</h3><p>{s.text}</p></div></li>
            ))}
          </ol>
        </div>
        <div className="route">
          <div className="rhead">
            <span>Discord'u açmaya çalışırken</span>
            <button className="sw" role="switch" aria-checked={on} onClick={() => setOn((v) => !v)}>
              <span className="knob" />LocalDNS {on ? 'açık' : 'kapalı'}
            </button>
          </div>
          <div className={`lane ${on ? 'hot' : 'cut'}`}>
            <Node icon="head" title="Discord" sub="uygulama ve tarayıcı" hot />
            <Wire flow blocked={!on} />
            {on
              ? <Node icon="node" title="LocalDNS" chips={['DoH 1.1.1.1', 'TLS bölme', 'UDP aşması']} hot />
              : <Node icon="block" title="Sağlayıcı engeli" sub="DNS ve DPI engeli" />}
            <Wire flow={on} />
            <Node icon="server" title="Discord sunucuları" sub={on ? 'sohbet ve ses' : 'ulaşılamıyor'} hot={on} />
          </div>
          <p className="rcap">{on ? 'Discord trafiği LocalDNS üzerinden sunuculara ulaşır.' : 'LocalDNS olmadan Discord bağlantısı engele takılır.'}</p>
          <div className="lane">
            <Node icon="apps" title="Diğer programlar" sub="oyunlar, tarayıcı, Windows" />
            <Wire flow />
            <Node icon="globe" title="Normal DNS" sub="hiç dokunulmaz" />
            <Wire flow />
            <Node icon="server" title="İnternet" sub="her zamanki gibi" />
          </div>
        </div>
      </div>
    </section>
  );
}
