// Projenin anlık durumu: indirmeler, sürümler, son sürümden sonraki değişiklikler, testler, ziyaretler, site ve duyuru
import { REPO, gh, guard, send } from './_lib.js';

const platform = (n) => {
  n = n.toLowerCase();
  if (n.endsWith('.apk')) return 'Android';
  if (n.includes('macos')) return 'macOS';
  if (n.includes('linux') || n.endsWith('.deb') || n.endsWith('.rpm')) return 'Linux';
  if (n.endsWith('.exe') || n.endsWith('.zip')) return 'Windows';
  return null;
};
const soft = (p) => p.catch(() => null);

export default async function handler(req, res) {
  if (!guard(req, res)) return;
  try {
    const host = `https://${req.headers['x-forwarded-host'] || req.headers.host}`;
    const [repo, rels, issues, runs, views, clones, notice, home, news] = await Promise.all([
      gh(`/repos/${REPO}`),
      gh(`/repos/${REPO}/releases?per_page=100`),
      soft(gh(`/repos/${REPO}/issues?state=open&per_page=20`)),
      soft(gh(`/repos/${REPO}/actions/runs?per_page=10`)),
      soft(gh(`/repos/${REPO}/traffic/views`)),
      soft(gh(`/repos/${REPO}/traffic/clones`)),
      soft(gh(`/repos/${REPO}/contents/web/public/duyuru.json?ref=main`)),
      soft(fetch(host + '/').then((r) => r.status)),
      soft(fetch(host + '/yenilikler.html').then((r) => r.status)),
    ]);
    const byPlatform = {};
    let total = 0;
    const releases = rels.map((r) => {
      let n = 0;
      for (const a of r.assets || []) {
        const p = platform(a.name);
        if (!p) continue;
        n += a.download_count; byPlatform[p] = (byPlatform[p] || 0) + a.download_count;
      }
      total += n;
      return { tag: r.tag_name, date: r.published_at || r.created_at, downloads: n, draft: r.draft };
    });
    const latest = releases.find((r) => !r.draft) || null;
    let sinceLatest = [];
    if (latest) {
      const cmp = await soft(gh(`/repos/${REPO}/compare/${latest.tag}...main`));
      sinceLatest = (cmp?.commits || []).slice(-40).map((c) => ({ sha: c.sha.slice(0, 7), msg: c.commit.message.split('\n')[0], date: c.commit.committer?.date }));
    }
    let noticeData = null;
    try { noticeData = notice?.content ? JSON.parse(Buffer.from(notice.content, 'base64').toString('utf8')) : null; } catch { /* yok */ }
    send(res, 200, {
      at: new Date().toISOString(),
      repo: { stars: repo.stargazers_count, forks: repo.forks_count, watchers: repo.subscribers_count },
      downloads: { total, byPlatform },
      releases: releases.slice(0, 15), latest, sinceLatest,
      issues: (issues || []).map((i) => ({ n: i.number, title: i.title, pr: Boolean(i.pull_request), url: i.html_url, date: i.created_at })),
      runs: (runs?.workflow_runs || []).map((r) => ({ name: r.name, status: r.status, conclusion: r.conclusion, sha: r.head_sha.slice(0, 7), title: r.display_title, date: r.created_at, url: r.html_url })),
      traffic: views ? { views: views.count, uniques: views.uniques, clones: clones?.count ?? null, days: (views.views || []).map((v) => ({ d: v.timestamp.slice(0, 10), n: v.count })) } : null,
      site: { home, news },
      notice: noticeData,
    });
  } catch (e) {
    send(res, 502, { error: 'GitHub bilgileri alınamadı: ' + e.message });
  }
}
