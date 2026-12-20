import { useRef } from 'react';
import { useLiquidIndicator } from '../liquidTab.js';

// Liquid glass sekmeler: seçili sekmenin arkasındaki cam damla yeni sekmeye akar (bkz. liquidTab.js).
// Ok tuşlarıyla gezilir; telefondaki 2x2 dizilişte çapraz geçişler de akar.
export default function PTabs({ items, value, onChange, label, idPrefix }) {
  const box = useRef(null);
  const pind = useRef(null);
  useLiquidIndicator(box, pind, '[aria-selected="true"]', value, { icon: 'svg' });

  const onKey = (e) => {
    const i = items.findIndex((t) => t.id === value);
    let n = -1;
    if (e.key === 'ArrowRight') n = (i + 1) % items.length;
    else if (e.key === 'ArrowLeft') n = (i - 1 + items.length) % items.length;
    else if (e.key === 'Home') n = 0;
    else if (e.key === 'End') n = items.length - 1;
    if (n < 0) return;
    e.preventDefault();
    onChange(items[n].id);
    box.current?.querySelectorAll('button')[n]?.focus();
  };

  return (
    <div className="ptabs glass" role="tablist" aria-label={label} ref={box} onKeyDown={onKey}>
      <span className="pind" ref={pind} aria-hidden="true" style={{ opacity: 0 }}><i /><b /></span>
      {items.map((t) => (
        <button key={t.id} role="tab" id={`${idPrefix}-t-${t.id}`} aria-controls={`${idPrefix}-p-${t.id}`}
          aria-selected={t.id === value} tabIndex={t.id === value ? 0 : -1} onClick={() => onChange(t.id)}>
          {t.icon}{t.label}{t.count != null && <small>{t.count}</small>}
        </button>
      ))}
    </div>
  );
}
