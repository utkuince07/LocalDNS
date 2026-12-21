// Duyuru: web/public/duyuru.json dosyasını GitHub'a yazar; site birkaç dakikada yenilenir
import { REPO, gh, guard, send } from './_lib.js';

const PATH = 'web/public/duyuru.json';
const clean = (s) => String(s || '').replace(/[<>]/g, '').trim().slice(0, 280);

export default async function handler(req, res) {
  if (!guard(req, res, { method: 'POST' })) return;
  const b = req.body || {};
  const id = new Date().toISOString().replace(/\.\d+Z$/, 'Z');
  let data;
  if (b.active) {
    const tr = clean(b.tr);
    if (!tr) return send(res, 400, { error: 'Türkçe metin boş olamaz.' });
    const link = /^https:\/\/\S+$/.test(b.link || '') ? String(b.link).slice(0, 300) : '';
    data = { id, active: true, level: b.level === 'warn' ? 'warn' : 'info', tr, en: clean(b.en), link };
  } else {
    data = { id, active: false };
  }
  try {
    const cur = await gh(`/repos/${REPO}/contents/${PATH}?ref=main`).catch((e) => (e.status === 404 ? null : Promise.reject(e)));
    const r = await gh(`/repos/${REPO}/contents/${PATH}`, {
      method: 'PUT',
      body: JSON.stringify({
        message: data.active ? `Duyuru: ${data.tr.slice(0, 60)}` : 'Duyuru kaldırıldı',
        content: Buffer.from(JSON.stringify(data, null, 2) + '\n').toString('base64'),
        branch: 'main',
        ...(cur?.sha ? { sha: cur.sha } : {}),
        committer: { name: 'LocalDNS', email: 'localdns@users.noreply.github.com' },
      }),
    });
    send(res, 200, { ok: true, notice: data, commit: r.commit?.html_url });
  } catch (e) {
    send(res, 502, { error: 'Duyuru kaydedilemedi: ' + e.message });
  }
}
