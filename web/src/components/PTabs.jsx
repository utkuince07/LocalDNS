import { useLayoutEffect, useRef, useState } from 'react';

// Kayan göstergeli sekmeler: ok tuşlarıyla gezilir, seçili sekmenin arkasında hap kayar.
export default function PTabs({ items, value, onChange, label, idPrefix }) {
  const box = useRef(null);
  const [ind, setInd] = useState(null);

  useLayoutEffect(() => {
    const place = () => {
      const b = box.current?.querySelector('[aria-selected="true"]');
      if (b) setInd({ x: b.offsetLeft, y: b.offsetTop, w: b.offsetWidth, h: b.offsetHeight });
    };
    place();
    const ro = new ResizeObserver(place);
    if (box.current) ro.observe(box.current);
    return () => ro.disconnect();
  }, [value]);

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
      {ind && <span className="pind" aria-hidden="true" style={{ transform: `translate(${ind.x}px,${ind.y}px)`, width: ind.w, height: ind.h }}><i key={value} /></span>}
      {items.map((t) => (
        <button key={t.id} role="tab" id={`${idPrefix}-t-${t.id}`} aria-controls={`${idPrefix}-p-${t.id}`}
          aria-selected={t.id === value} tabIndex={t.id === value ? 0 : -1} onClick={() => onChange(t.id)}>
          {t.icon}{t.label}{t.count != null && <small>{t.count}</small>}
        </button>
      ))}
    </div>
  );
}
