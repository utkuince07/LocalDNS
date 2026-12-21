// Yönetim sitesinin saf yardımcıları (testli)
export const num = (n) => (n ?? 0).toLocaleString('tr-TR');

export function ago(iso, now = Date.now()) {
  if (!iso) return '';
  const m = (now - new Date(iso).getTime()) / 60000;
  if (m < 1) return 'az önce';
  if (m < 60) return `${Math.round(m)} dk önce`;
  if (m < 1440) return `${Math.round(m / 60)} sa önce`;
  if (m < 1440 * 7) return `${Math.round(m / 1440)} gün önce`;
  return new Date(iso).toLocaleDateString('tr-TR', { day: 'numeric', month: 'short' });
}

export const shortDate = (iso) => (iso ? new Date(iso).toLocaleDateString('tr-TR', { day: 'numeric', month: 'short' }) : '');

// v2.0.43 → { patch: '2.0.44', minor: '2.1.0', major: '3.0.0' }
export function nextVersions(tag) {
  const m = /^v?(\d+)\.(\d+)\.(\d+)$/.exec(tag || '');
  if (!m) return null;
  const [a, b, c] = m.slice(1).map(Number);
  return { patch: `${a}.${b}.${c + 1}`, minor: `${a}.${b + 1}.0`, major: `${a + 1}.0.0` };
}

export const validVersion = (v) => /^\d+\.\d+\.\d+$/.test(String(v || '').trim().replace(/^v/, ''));
export const safeUrl = (u) => (/^https:\/\/\S+$/.test(u || '') ? u : '');

// Kullanıcıyı ilgilendirmeyen değişiklikler (site, test, belge, otomatik güncelleme) sürüm notlarına önerilmez
const SKIP = /^(CI|Test|Site|README|Paketler|Ekran|Belge|Tanıtım|Yönetim|Duyuru|Gereksiz|Merge|Bump|Revert)\b/i;
export const userFacing = (msg) => !SKIP.test(String(msg || '').trim());

export const notesFrom = (msgs) => msgs.map((m) => `- ${m.trim()}`).join('\n');

// Testlerin son durumu: başarılı / başarısız / sürüyor / iptal
export function runState(r) {
  if (!r) return 'none';
  if (r.status !== 'completed') return 'run';
  if (r.conclusion === 'success') return 'ok';
  if (r.conclusion === 'cancelled' || r.conclusion === 'skipped') return 'skip';
  return 'bad';
}
