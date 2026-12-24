import Icon from './Icons.jsx';
import { NAV } from '../data.js';

// Bölüm etiketi: başlığın üstünde "02 · Uygulama" gibi sıra numarası ve adı. Ziyaretçi sayfanın neresinde
// olduğunu ve üst menüdeki hangi simgenin bu bölüm olduğunu görür (aynı simge, aynı ad).
export default function Eyebrow({ id }) {
  const i = NAV.findIndex((n) => n.id === id);
  if (i < 0) return null;
  const n = NAV[i];
  return (
    <p className="eyebrow">
      <span className="ebn">{String(i + 1).padStart(2, '0')}</span>
      <Icon name={n.icon} size={15} />
      {n.label}
      <i aria-hidden="true" />
    </p>
  );
}
