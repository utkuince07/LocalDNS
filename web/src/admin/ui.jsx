// Ortak parçalar: kart, onay penceresi, bildirim
import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';
import Icon from './Icon.jsx';

export function Card({ title, icon, action, className = '', children }) {
  return (
    <section className={`card ${className}`}>
      {(title || action) && (
        <header className="card-h">
          {title && <h3>{icon && <Icon name={icon} size={16} />}{title}</h3>}
          {action}
        </header>
      )}
      {children}
    </section>
  );
}

export function Skeleton({ h = 18, w = '100%' }) {
  return <span className="sk" style={{ height: h, width: w }} />;
}

const ToastContext = createContext(() => {});
export const useToast = () => useContext(ToastContext);

export function ToastHost({ children }) {
  const [list, setList] = useState([]);
  const push = useCallback((text, kind = 'ok') => {
    const id = Math.random().toString(36).slice(2);
    setList((l) => [...l, { id, text, kind }]);
    setTimeout(() => setList((l) => l.filter((t) => t.id !== id)), kind === 'bad' ? 9000 : 6000);
  }, []);
  return (
    <ToastContext.Provider value={push}>
      {children}
      <div className="toasts" role="status" aria-live="polite">
        {list.map((t) => (
          <div key={t.id} className={`toast ${t.kind}`}>
            <Icon name={t.kind === 'bad' ? 'alert' : 'check'} />
            <span>{t.text}</span>
            <button type="button" aria-label="Kapat" onClick={() => setList((l) => l.filter((x) => x.id !== t.id))}><Icon name="x" size={16} /></button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}

// Onay penceresi: geri alınamayan işlerden önce
export function Confirm({ open, title, children, okText = 'Onayla', danger, busy, onOk, onCancel }) {
  const ref = useRef(null);
  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (open && !d.open) d.showModal();
    if (!open && d.open) d.close();
  }, [open]);
  return (
    <dialog ref={ref} className="modal" onCancel={(e) => { e.preventDefault(); if (!busy) onCancel(); }}>
      <h3>{title}</h3>
      <div className="modal-b">{children}</div>
      <div className="modal-f">
        <button type="button" className="b ghost" onClick={onCancel} disabled={busy}>Vazgeç</button>
        <button type="button" className={`b ${danger ? 'danger' : ''}`} onClick={onOk} disabled={busy}>{busy ? 'Bekle…' : okText}</button>
      </div>
    </dialog>
  );
}
