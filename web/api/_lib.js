// Yönetim sitesinin ortak sunucu kodu (Vercel işlevleri). Gizli bilgiler yalnızca Vercel ortam değişkenlerinde durur:
//   ADMIN_PASSWORD  yönetim şifresi (en az 12 karakter)
//   GITHUB_TOKEN    yalnızca bu depoya izinli GitHub anahtarı (Contents: yazma, Actions: okuma, Administration: okuma)
import { createHash, createHmac, timingSafeEqual } from 'node:crypto';

export const REPO = 'utkuince07/LocalDNS';
const COOKIE = 'ld_admin';
const HOURS = 8;

const sha = (s) => createHash('sha256').update(String(s)).digest();
export const configured = () => Boolean(process.env.ADMIN_PASSWORD && process.env.GITHUB_TOKEN);
const key = () => sha(`ld-admin|${process.env.ADMIN_PASSWORD}|${process.env.GITHUB_TOKEN}`);
const sign = (v) => createHmac('sha256', key()).update(v).digest('base64url');

export function passwordOk(pw) {
  const real = process.env.ADMIN_PASSWORD || '';
  if (real.length < 12 || typeof pw !== 'string') return false;
  return timingSafeEqual(sha(pw), sha(real));
}

export function setSession(res) {
  const exp = String(Date.now() + HOURS * 3600e3);
  res.setHeader('Set-Cookie', `${COOKIE}=${exp}.${sign(exp)}; Path=/api; HttpOnly; Secure; SameSite=Strict; Max-Age=${HOURS * 3600}`);
}
export function clearSession(res) {
  res.setHeader('Set-Cookie', `${COOKIE}=; Path=/api; HttpOnly; Secure; SameSite=Strict; Max-Age=0`);
}
function hasSession(req) {
  const m = /(?:^|;\s*)ld_admin=(\d+)\.([\w-]+)/.exec(req.headers.cookie || '');
  if (!m || !configured() || Number(m[1]) < Date.now()) return false;
  const a = Buffer.from(m[2]), b = Buffer.from(sign(m[1]));
  return a.length === b.length && timingSafeEqual(a, b);
}

export function send(res, code, body) {
  res.setHeader('Cache-Control', 'no-store');
  res.setHeader('X-Content-Type-Options', 'nosniff');
  res.status(code).json(body);
}

// İstek başka bir siteden gelemesin: yazma isteklerinde Origin bu site olmalı ve özel başlık bulunmalı
export function guard(req, res, { method = 'GET', auth = true } = {}) {
  if (req.method !== method) { send(res, 405, { error: 'Bu istek türü desteklenmiyor.' }); return false; }
  if (method !== 'GET') {
    const host = req.headers['x-forwarded-host'] || req.headers.host;
    let originHost = '';
    try { originHost = new URL(req.headers.origin || '').host; } catch { /* yok */ }
    if (!host || originHost !== host || req.headers['x-ld-admin'] !== '1') { send(res, 403, { error: 'İstek reddedildi.' }); return false; }
  }
  if (!configured()) { send(res, 503, { error: 'Yönetim sitesi henüz kurulmadı (Vercel ayarları eksik).' }); return false; }
  if (auth && !hasSession(req)) { send(res, 401, { error: 'Oturum yok ya da süresi doldu.' }); return false; }
  return true;
}

export async function gh(path, opts = {}) {
  const r = await fetch(`https://api.github.com${path}`, {
    ...opts,
    headers: {
      Accept: 'application/vnd.github+json',
      Authorization: `Bearer ${process.env.GITHUB_TOKEN}`,
      'X-GitHub-Api-Version': '2022-11-28',
      'User-Agent': 'localdns-admin',
      ...(opts.body ? { 'Content-Type': 'application/json' } : {}),
    },
  });
  const text = await r.text();
  let data;
  try { data = text ? JSON.parse(text) : null; } catch { data = text; }
  if (!r.ok) { const e = new Error(data?.message || `GitHub ${r.status}`); e.status = r.status; throw e; }
  return data;
}

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
