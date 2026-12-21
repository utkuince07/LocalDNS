// Sunucuyla konuşma: bütün yetkili işler /api altında, çerezle
export class AuthError extends Error {}

export async function api(path, method = 'GET', body) {
  const r = await fetch(`/api/${path}`, {
    method, credentials: 'same-origin', cache: 'no-store',
    headers: { 'X-LD-Admin': '1', ...(body ? { 'Content-Type': 'application/json' } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  });
  let j = {};
  try { j = await r.json(); } catch { /* boş yanıt */ }
  if (r.status === 401 && path !== 'login') throw new AuthError(j.error || 'Oturum yok');
  if (!r.ok) throw new Error(j.error || `Sunucu hatası (${r.status})`);
  return j;
}
