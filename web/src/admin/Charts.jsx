// Küçük, bağımlılıksız grafikler. Tek seri: tek renk, açıklama kutusu yok; değer üzerine gelince ipucunda.
import { useId, useState } from 'react';
import { num, shortDate } from './util.js';

// Yatay çubuklar (platformlar, sürümler). Her satırın adı ve değeri yazılı; çubuk yalnızca oranı gösterir.
export function Bars({ rows, unit = 'indirme', highlight }) {
  const max = Math.max(1, ...rows.map((r) => r.value));
  if (!rows.length) return <p className="empty">Henüz veri yok.</p>;
  return (
    <ul className="hbars">
      {rows.map((r) => (
        <li key={r.label} className={highlight === r.label ? 'hl' : ''} title={`${r.label}: ${num(r.value)} ${unit}`}>
          <span className="hb-l">{r.label}{r.sub && <small>{r.sub}</small>}</span>
          <span className="hb-t"><i style={{ transform: `scaleX(${r.value / max})` }} /></span>
          <b className="hb-v">{num(r.value)}</b>
        </li>
      ))}
    </ul>
  );
}

// Günlük ziyaret: alan grafiği, üzerine gelince dikey çizgi ve ipucu
export function Area({ days, height = 170 }) {
  const id = useId().replace(/:/g, '');
  const [hover, setHover] = useState(null);
  if (!days?.length) return <p className="empty">Ziyaret verisi yok.</p>;
  const W = 600, H = height, pt = 14, pb = 26, n = days.length;
  const max = Math.max(1, ...days.map((d) => d.n));
  const nice = max <= 5 ? 5 : Math.ceil(max / 5) * 5;
  const x = (i) => (n === 1 ? W / 2 : (i / (n - 1)) * W);
  const y = (v) => pt + (1 - v / nice) * (H - pt - pb);
  const line = days.map((d, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(d.n).toFixed(1)}`).join('');
  const area = `${line}L${W},${H - pb}L0,${H - pb}Z`;
  const h = hover == null ? null : days[hover];
  const move = (e) => {
    const b = e.currentTarget.getBoundingClientRect();
    setHover(Math.max(0, Math.min(n - 1, Math.round(((e.clientX - b.left) / b.width) * (n - 1)))));
  };
  return (
    <div className="area">
      <svg viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" role="img"
        aria-label={`Son ${n} günde günlük ziyaret, en yüksek ${num(max)}`}
        onPointerMove={move} onPointerLeave={() => setHover(null)}>
        <defs>
          <linearGradient id={`g${id}`} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="var(--ac)" stopOpacity=".32" />
            <stop offset="1" stopColor="var(--ac)" stopOpacity="0" />
          </linearGradient>
        </defs>
        {[0, .5, 1].map((f) => <line key={f} className="grid" x1="0" x2={W} y1={y(nice * f)} y2={y(nice * f)} vectorEffect="non-scaling-stroke" />)}
        <path d={area} fill={`url(#g${id})`} />
        <path d={line} className="ln" vectorEffect="non-scaling-stroke" />
        {h && <line className="cross" x1={x(hover)} x2={x(hover)} y1={pt} y2={H - pb} vectorEffect="non-scaling-stroke" />}
      </svg>
      {h && (
        <>
          <span className="dot" style={{ left: `${(x(hover) / W) * 100}%`, top: `${(y(h.n) / H) * 100}%` }} />
          <div className="tip" style={{ left: `${(x(hover) / W) * 100}%` }}><b>{num(h.n)}</b> ziyaret<small>{shortDate(h.d)}</small></div>
        </>
      )}
      <div className="axis"><span>{shortDate(days[0].d)}</span><span>{shortDate(days[n - 1].d)}</span></div>
      <div className="ymax">{num(nice)}</div>
    </div>
  );
}

// Sürümlere göre indirme: sütunlar, eskiden yeniye
export function Columns({ rows, height = 170 }) {
  const [hover, setHover] = useState(null);
  if (!rows.length) return <p className="empty">Henüz sürüm yok.</p>;
  const max = Math.max(1, ...rows.map((r) => r.value));
  return (
    <div className="cols" style={{ height }} onPointerLeave={() => setHover(null)}>
      {rows.map((r, i) => (
        <button type="button" key={r.label} className={`col${hover === i ? ' on' : ''}${i === rows.length - 1 ? ' last' : ''}`}
          onPointerEnter={() => setHover(i)} onFocus={() => setHover(i)} onBlur={() => setHover(null)}
          aria-label={`${r.label}: ${num(r.value)} indirme`}>
          <i style={{ height: `${Math.max(2, (r.value / max) * 100)}%` }} />
          <span>{r.label.replace(/^v\d+\./, '')}</span>
          {hover === i && <em className="tip"><b>{num(r.value)}</b> indirme<small>{r.label}{r.date ? ` · ${shortDate(r.date)}` : ''}</small></em>}
        </button>
      ))}
    </div>
  );
}
