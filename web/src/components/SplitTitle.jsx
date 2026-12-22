import { Fragment } from 'react';

// Başlığın kelimeleri sırayla, bir perdenin arkasından yükselerek gelir (yalnızca transform / opacity).
// Ekran okuyucular başlığı tek parça okur; kelime parçaları onlardan gizlenir.
export default function SplitTitle({ text, as: Tag = 'h1', className = '' }) {
  const words = String(text).split(/\s+/).filter(Boolean);
  return (
    <Tag className={`split ${className}`} aria-label={text}>
      {words.map((w, i) => (
        // kelimeler sabit: sıra numarası anahtar olarak güvenli
        // eslint-disable-next-line @eslint-react/no-array-index-key
        <Fragment key={`${w}-${i}`}>
          <span className="w" aria-hidden="true"><span style={{ '--i': i }}>{w}</span></span>
          {i < words.length - 1 ? ' ' : null}
        </Fragment>
      ))}
    </Tag>
  );
}
