import { MODES } from '../data.js';

// Windows sistem tepsisi menüsü: demo ile aynı durumu gösterir ve yönetir
export default function TrayMenu({ demo }) {
  const { state, mode } = demo;
  const on = state === 'açık';
  const busy = state === 'başlıyor' || state === 'duruyor';
  const name = MODES.find((m) => m.id === mode).name;
  const tip = on ? `LocalDNS – Bağlı (${name} modu)` : busy ? 'LocalDNS – Bekleyin…' : 'LocalDNS – Kapalı';
  return (
    <div className="tray">
      <div className="tt" aria-live="polite">{tip}</div>
      <div className="menu" role="menu" aria-label="Tepsi menüsü">
        <button role="menuitem" className="d" onClick={() => demo.setTab('home')}>LocalDNS'i aç</button>
        <button role="menuitem" disabled={busy} onClick={demo.toggle}>{on ? 'Bağlantıyı kes' : `Bağlan (${name} modu)`}</button>
        <hr />
        {MODES.map((m) => (
          <button key={m.id} role="menuitemradio" aria-checked={mode === m.id} disabled={busy} onClick={() => demo.switchMode(m.id)}>
            <span className="ck">{mode === m.id ? '✓' : ''}</span>{m.name} modu
          </button>
        ))}
        <hr />
        <button role="menuitem" disabled={!on} onClick={demo.disconnect} title="Demo: bağlantıyı keser">Çıkış</button>
      </div>
      <div className="bar" aria-hidden="true">TR&nbsp;&nbsp;^ <i className={on ? 'on' : ''} /> 21:40</div>
    </div>
  );
}
