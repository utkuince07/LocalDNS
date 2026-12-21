// Sürüm yayınla: main'in son hâline vX.Y.Z etiketi koyar ve notlarla sürümü açar.
// Etiket, "Sürüm" iş akışını başlatır; o da dosyaları derleyip bu sürüme ekler (notlara dokunmaz).
import { REPO, gh, guard, send } from './_lib.js';

export default async function handler(req, res) {
  if (!guard(req, res, { method: 'POST' })) return;
  const v = String(req.body?.version || '').trim().replace(/^v/, '');
  const notes = String(req.body?.notes || '').trim().slice(0, 20000);
  if (!/^\d+\.\d+\.\d+$/.test(v)) return send(res, 400, { error: 'Sürüm numarası 2.0.44 gibi olmalı.' });
  if (!notes) return send(res, 400, { error: 'Sürüm notları boş olamaz.' });
  const tag = 'v' + v;
  try {
    const exists = await gh(`/repos/${REPO}/git/ref/tags/${tag}`).then(() => true, (e) => (e.status === 404 ? false : Promise.reject(e)));
    if (exists) return send(res, 409, { error: `${tag} zaten var. Başka bir numara seç.` });
    const main = await gh(`/repos/${REPO}/git/ref/heads/main`);
    await gh(`/repos/${REPO}/git/refs`, { method: 'POST', body: JSON.stringify({ ref: `refs/tags/${tag}`, sha: main.object.sha }) });
    const rel = await gh(`/repos/${REPO}/releases`, { method: 'POST', body: JSON.stringify({ tag_name: tag, name: `LocalDNS ${tag}`, body: notes, draft: false }) });
    send(res, 200, { ok: true, url: rel.html_url, tag });
  } catch (e) {
    send(res, 502, { error: 'Sürüm açılamadı: ' + e.message });
  }
}
