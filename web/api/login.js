import { clearSession, guard, passwordOk, send, setSession, sleep } from './_lib.js';

export default async function handler(req, res) {
  if (req.method === 'DELETE') { clearSession(res); return send(res, 200, { ok: true }); }
  if (!guard(req, res, { method: 'POST', auth: false })) return;
  const pw = req.body?.password;
  if (!passwordOk(pw)) {
    await sleep(1500); // tahmin denemelerini yavaşlat
    return send(res, 401, { error: 'Şifre yanlış.' });
  }
  setSession(res);
  send(res, 200, { ok: true });
}
