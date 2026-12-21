// Duyuru: proje sahibinin panelden yayınladığı kısa mesaj (public/duyuru.json). Site ve uygulama aynı dosyayı okur.
// Bozuk ya da eksik dosya hiçbir şey göstermez; metin her zaman düz yazı olarak basılır.
export function parseNotice(raw, lang = 'tr') {
  if (!raw || typeof raw !== 'object' || raw.active !== true) return null;
  const text = String((lang === 'en' && raw.en) || raw.tr || '').trim().slice(0, 280);
  if (!text) return null;
  const link = typeof raw.link === 'string' && /^https:\/\/[^\s]+$/.test(raw.link) ? raw.link : '';
  return { id: String(raw.id || text), level: raw.level === 'warn' ? 'warn' : 'info', text, link };
}
