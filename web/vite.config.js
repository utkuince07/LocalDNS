import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { readFileSync } from 'node:fs';

// Depo ve son sürüm bilgisi: GitHub Pages iş akışı bunları ortam değişkeniyle verir. Verilmezse (Vercel ya da
// elle derleme) depo adı varsayılandır, son sürümün adı ve tarihi derleme sırasında GitHub'dan bir kez sorulur;
// ulaşılamazsa sürüm, sürüm iş akışının depoya yazdığı Homebrew tarifinden okunur (tarihsiz).
const REPO = process.env.VITE_REPO || 'utkuince07/LocalDNS';

async function latestRelease() {
  if (process.env.VITE_VERSION) return { tag: process.env.VITE_VERSION, date: process.env.VITE_DATE || '' };
  try {
    const r = await fetch(`https://api.github.com/repos/${REPO}/releases/latest`, {
      headers: { Accept: 'application/vnd.github+json', 'User-Agent': 'localdns-site-build' },
      signal: AbortSignal.timeout(8000),
    });
    if (!r.ok) throw new Error(`HTTP ${r.status}`);
    const j = await r.json();
    return { tag: j.tag_name || '', date: j.published_at || '' };
  } catch (e) {
    let tag = '';
    try {
      const m = readFileSync(new URL('../Formula/localdns.rb', import.meta.url), 'utf8').match(/version "([^"]+)"/);
      if (m) tag = `v${m[1]}`;
    } catch { /* tarif yok */ }
    console.warn(`[site] GitHub'dan son sürüm alınamadı (${e.message}); sürüm: ${tag || 'yok'}`);
    return { tag, date: '' };
  }
}

export default defineConfig(async () => {
  const rel = await latestRelease();
  return {
    plugins: [react()],
    // base './' : derlenen dist/ klasörü herhangi bir klasörden ya da sunucudan çalışır
    base: './',
    build: { assetsInlineLimit: 0 },
    define: {
      'import.meta.env.VITE_REPO': JSON.stringify(REPO),
      'import.meta.env.VITE_VERSION': JSON.stringify(rel.tag),
      'import.meta.env.VITE_DATE': JSON.stringify(rel.date),
    },
  };
});
