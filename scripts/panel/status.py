#!/usr/bin/env python3
"""Yönetim paneli için projenin anlık durumunu JSON olarak yazar (gh CLI ile, yalnızca okur).
Kullanım: python3 scripts/panel/status.py > durum.json"""
import json, subprocess, urllib.request, datetime

R = 'utkuince07/LocalDNS'


def gh(path):
    out = subprocess.run(['gh', 'api', path], capture_output=True, text=True)
    return json.loads(out.stdout) if out.returncode == 0 and out.stdout.strip() else None


def plat(name):
    n = name.lower()
    if n.endswith('.apk'):
        return 'Android'
    if 'macos' in n:
        return 'macOS'
    if 'linux' in n:
        return 'Linux'
    if n.endswith('.exe') or n.endswith('.zip'):
        return 'Windows'
    return None


repo = gh(f'repos/{R}') or {}
rels = gh(f'repos/{R}/releases?per_page=100') or []
releases, by_plat, total = [], {}, 0
for r in rels:
    n = 0
    for a in r.get('assets', []):
        p = plat(a['name'])
        if p:
            by_plat[p] = by_plat.get(p, 0) + a['download_count']
            n += a['download_count']
    total += n
    releases.append({'tag': r['tag_name'], 'date': r.get('published_at'), 'downloads': n, 'draft': r.get('draft', False)})

latest = next((r for r in releases if not r['draft']), None)
since = []
if latest:
    cmp = gh(f"repos/{R}/compare/{latest['tag']}...main") or {}
    since = [{'sha': c['sha'][:7], 'msg': c['commit']['message'].split('\n')[0], 'date': c['commit']['author']['date']}
             for c in cmp.get('commits', [])][-40:]

issues = [{'n': i['number'], 'title': i['title'], 'pr': 'pull_request' in i, 'url': i['html_url'], 'date': i['created_at']}
          for i in (gh(f'repos/{R}/issues?state=open&per_page=30') or [])]
runs = [{'name': r['name'], 'status': r['status'], 'conclusion': r['conclusion'], 'sha': r['head_sha'][:7],
         'title': r['display_title'], 'date': r['created_at'], 'url': r['html_url']}
        for r in ((gh(f'repos/{R}/actions/runs?per_page=10') or {}).get('workflow_runs', []))]
views = gh(f'repos/{R}/traffic/views') or {}
clones = gh(f'repos/{R}/traffic/clones') or {}


def site(url):
    try:
        with urllib.request.urlopen(urllib.request.Request(url, headers={'User-Agent': 'localdns-panel'}), timeout=15) as r:
            return r.status
    except Exception as e:  # noqa: BLE001
        return getattr(e, 'code', 0)


print(json.dumps({
    'at': datetime.datetime.now(datetime.timezone.utc).isoformat(timespec='seconds'),
    'repo': {'stars': repo.get('stargazers_count'), 'forks': repo.get('forks_count'), 'watchers': repo.get('subscribers_count')},
    'downloads': {'total': total, 'byPlatform': by_plat},
    'releases': releases[:15],
    'latest': latest,
    'sinceLatest': since,
    'issues': issues,
    'runs': runs,
    'traffic': {'views': views.get('count'), 'uniques': views.get('uniques'), 'clones': clones.get('count'),
                'days': [{'d': v['timestamp'][:10], 'n': v['count']} for v in views.get('views', [])]},
    'site': {'home': site('https://localdns.vercel.app/'), 'news': site('https://localdns.vercel.app/yenilikler.html')},
}, ensure_ascii=False))
