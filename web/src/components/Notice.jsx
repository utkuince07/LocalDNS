import { useEffect, useState } from 'react';
import { parseNotice } from '../notice.js';
import { lang, t } from '../i18n.js';

const KEY = 'ld.notice.closed';

// Sayfanın üstündeki duyuru çubuğu. Sayfa açıldıktan sonra okunur (sayfayı yavaşlatmaz); kapatılınca o duyuru bir daha görünmez.
export default function Notice() {
  const [n, setN] = useState(null);
  useEffect(() => {
    const ac = new AbortController();
    fetch(`${import.meta.env.BASE_URL}duyuru.json`, { cache: 'no-cache', signal: ac.signal })
      .then((r) => (r.ok ? r.json() : null))
      .then((j) => {
        const p = parseNotice(j, lang);
        let closed = '';
        try { closed = localStorage.getItem(KEY) || ''; } catch { /* gizli sekme */ }
        if (p && p.id !== closed) setN(p);
      })
      .catch(() => {});
    return () => ac.abort();
  }, []);
  if (!n) return null;
  const close = () => {
    try { localStorage.setItem(KEY, n.id); } catch { /* gizli sekme */ }
    setN(null);
  };
  return (
    <div className={`notice ${n.level}`} role="status">
      <b>{n.level === 'warn' ? t('Uyarı', 'Notice') : t('Duyuru', 'News')}</b>
      <span>
        {n.text}
        {n.link && <> <a href={n.link}>{t('Ayrıntılar', 'Details')}</a></>}
      </span>
      <button type="button" onClick={close} aria-label={t('Duyuruyu kapat', 'Close notice')}>×</button>
    </div>
  );
}
