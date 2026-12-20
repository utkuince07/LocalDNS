// Simge dosyalarını icon.svg'den üretir: node packaging/icon/render.js (Playwright gerekir).
// Android 8+ için uyarlanabilir simge ve Android 13+ temalı simge katmanları ayrıca vektör olarak durur: android/res/drawable/ic_launcher_{bg,fg,mono}.xml
// Ardından .ico için: python3 packaging/icon/ico.py
const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');
const R = path.resolve(__dirname, '../..');
const svg = fs.readFileSync(path.join(__dirname, 'icon.svg'), 'utf8');
const off = fs.readFileSync(path.join(__dirname, 'icon-off.svg'), 'utf8');
const ICONS = [
  ['winres/icon.png', 256], ['desktop/icons/icon.png', 128],
  ['android/res/mipmap-mdpi/ic_launcher.png', 48], ['android/res/mipmap-hdpi/ic_launcher.png', 72],
  ['android/res/mipmap-xhdpi/ic_launcher.png', 96], ['android/res/mipmap-xxhdpi/ic_launcher.png', 144],
  ['android/res/mipmap-xxxhdpi/ic_launcher.png', 192],
  ['fastlane/metadata/android/en-US/images/icon.png', 512], ['fastlane/metadata/android/tr-TR/images/icon.png', 512],
  ['packaging/msix/Assets/Square150x150Logo.png', 300], ['packaging/msix/Assets/Square44x44Logo.png', 88],
  ['packaging/msix/Assets/StoreLogo.png', 100], ['trayicons/on.png', 64],
  ['packaging/icon/icon-1024.png', 1024],
];
const page = (body, w, h, bg = 'transparent') => `<!doctype html><html><body style="margin:0;width:${w}px;height:${h}px;background:${bg};overflow:hidden">${body}</body></html>`;
const img = (s, size, pad = 0) => s.replace('width="1024" height="1024"', `width="${size}" height="${size}" style="display:block;margin:${pad}px"`);
(async () => {
  const b = await chromium.launch();
  const p = await b.newPage();
  const shot = async (html, w, h, out) => {
    await p.setViewportSize({ width: w, height: h });
    await p.setContent(html);
    await p.evaluate(() => document.fonts.ready);
    await p.screenshot({ path: path.join(R, out), omitBackground: true });
  };
  for (const [out, s] of ICONS) await shot(page(img(svg, s), s, s), s, s, out);
  await shot(page(img(off, 64), 64, 64), 64, 64, 'trayicons/off.png');
  // Windows geniş kutucuk: ortada simge, saydam zemin
  await shot(page(`<div style="width:620px;height:300px;display:grid;place-items:center">${img(svg, 200)}</div>`, 620, 300), 620, 300, 'packaging/msix/Assets/Wide310x150Logo.png');
  // Android TV afişi
  const woff = (w) => fs.readFileSync(path.join(R, `web/node_modules/@fontsource/inter/files/inter-latin-${w}-normal.woff2`)).toString('base64');
  const face = [400, 700].map((w) => `@font-face{font-family:I;font-weight:${w};src:url(data:font/woff2;base64,${woff(w)}) format('woff2')}`).join('');
  const font = 'I,sans-serif';
  await shot(page(`<style>${face}</style><div style="width:320px;height:180px;display:flex;align-items:center;gap:16px;padding:0 22px;box-sizing:border-box;font-family:${font};
    background:radial-gradient(70% 90% at 0% 0%,#2a3f9a 0,transparent 60%),radial-gradient(60% 80% at 100% 100%,#3b2a8a 0,transparent 60%),#0a0f1f">
    ${img(svg, 84)}<div><div style="color:#fff;font-weight:700;font-size:31px;letter-spacing:-.03em">LocalDNS</div>
    <div style="color:#aeb8d0;font-size:13.5px;margin-top:4px">Discord ve engelli siteler</div></div></div>`, 320, 180, '#0a0f1f'), 320, 180, 'android/res/drawable-xhdpi/banner.png');
  await b.close();
})();
