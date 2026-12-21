import { configured, send } from './_lib.js';

export default function handler(_req, res) {
  send(res, 200, { ok: true, configured: configured() });
}
