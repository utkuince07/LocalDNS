// LIQUID GLASS: sayfanın canlı katmanı.
//  1. Kırılma: Chromium'da cam kenarları arkadaki rengi büker (SVG yer değiştirme haritası, kenarda hafif renk ayrışması).
//  2. Eğilme: kartlar imleçle hafifçe üç boyutlu döner, yay gibi geri gelir.
//  3. Belirme: bölümler buğulu camdan netleşerek gelir.
//  4. Basma: düğme basınca içe göçer, ışık yayılır, bırakınca sıvı gibi esner (telefonda kaydırmayla karışmaz).
//  5. Işık: arka planda imleci gecikmeyle izleyen bir ışık lekesi; kaydırınca lekeler yavaşça kayar (derinlik).
//     Camların kenar parıltısı ışığın geldiği yöne döner: masaüstünde imleç, Android'de telefonun eğimi.
//  6. Mercek: imleç camın üstüne gelince kenar kırılması yumuşakça büyür.
//  7. Görünürlük: duvar kağıdı ve hale animasyonları yalnızca ekrandayken oynar (pil dostu).
// Hareketi azalt açıksa yalnızca durağan cam kalır; dokunmatik cihazda imleç efektleri çalışmaz.

const reduce = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const finePointer = () => window.matchMedia('(hover: hover) and (pointer: fine)').matches;

// ---------- 1. kırılma ----------
// Yalnızca Chromium backdrop-filter içinde url() SVG filtresi çizer; Safari/Firefox'ta düz buzlu cam kalır.
const canRefract = () => !!navigator.userAgentData?.brands?.some((b) => /Chromium/i.test(b.brand))
  && CSS.supports('backdrop-filter', 'url(#a) blur(1px)');

// Telefonda yalnızca menü ve ana düğme kırılır: her kırılan cam kaydırırken yeniden çizilir, pil ve akıcılık için az tutulur.
const MOBILE_REFRACT = new Set(['.nav', '.btn-primary']);
const isMobile = () => !finePointer() || window.innerWidth < 700;

const REFRACT = [
  ['.nav', { blur: 6, edge: 26, scale: 52 }],
  ['.hchip', { blur: 5, edge: 20, scale: 40 }],
  ['.ptabs', { blur: 6, edge: 18, scale: 36 }],
  ['.pill', { blur: 5, edge: 16, scale: 30 }],
  ['.btn-primary', { blur: 3, edge: 16, scale: 34 }],
  ['.btn-glass', { blur: 3, edge: 16, scale: 34 }],
  ['.iconbtn', { blur: 3, edge: 12, scale: 24 }],
];

let svgRoot = null;
let filterSeq = 0;
const mapCache = new Map();

function ensureSvg() {
  if (svgRoot) return svgRoot;
  svgRoot = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svgRoot.setAttribute('aria-hidden', 'true');
  svgRoot.style.cssText = 'position:absolute;width:0;height:0;overflow:hidden';
  document.body.appendChild(svgRoot);
  return svgRoot;
}

// Yuvarlak köşeli dikdörtgende kenara yakın noktalar içe doğru örneklenir (dışbükey mercek):
// R = x kayması, G = y kayması (128 = kayma yok). Yarım çözünürlükte üretilir, tarayıcı büyütür.
function displacementMap(w, h, r, edge) {
  const key = `${w}x${h}r${r}e${edge}`;
  if (mapCache.has(key)) return mapCache.get(key);
  const s = 0.5;
  const cw = Math.max(2, Math.round(w * s));
  const ch = Math.max(2, Math.round(h * s));
  const c = document.createElement('canvas');
  c.width = cw; c.height = ch;
  const ctx = c.getContext('2d');
  const img = ctx.createImageData(cw, ch);
  const hw = w / 2; const hh = h / 2;
  const rr = Math.min(r, hw, hh);
  const sdf = (x, y) => { // içeride negatif
    const qx = Math.abs(x - hw) - (hw - rr);
    const qy = Math.abs(y - hh) - (hh - rr);
    return Math.hypot(Math.max(qx, 0), Math.max(qy, 0)) + Math.min(Math.max(qx, qy), 0) - rr;
  };
  for (let j = 0; j < ch; j++) {
    for (let i = 0; i < cw; i++) {
      const x = (i + 0.5) / s; const y = (j + 0.5) / s;
      const d = -sdf(x, y);
      let dx = 0; let dy = 0;
      if (d > 0 && d < edge) {
        const nx = sdf(x + 1, y) - sdf(x - 1, y);
        const ny = sdf(x, y + 1) - sdf(x, y - 1);
        const n = Math.hypot(nx, ny) || 1;
        const t = 1 - d / edge;
        const m = t * t * (3 - 2 * t); // yumuşak geçiş
        dx = -(nx / n) * m; dy = -(ny / n) * m;
      }
      const o = (j * cw + i) * 4;
      img.data[o] = 128 + dx * 127;
      img.data[o + 1] = 128 + dy * 127;
      img.data[o + 2] = 128;
      img.data[o + 3] = 255;
    }
  }
  ctx.putImageData(img, 0, 0);
  const url = c.toDataURL();
  mapCache.set(key, url);
  return url;
}

// Kırmızı, yeşil ve mavi kanallar biraz farklı miktarda bükülür: camın kenarında ince bir gökkuşağı.
function makeFilter(w, h, r, opt) {
  const id = `lgf${++filterSeq}`;
  const href = displacementMap(w, h, r, opt.edge);
  const ns = 'http://www.w3.org/2000/svg';
  const f = document.createElementNS(ns, 'filter');
  f.setAttribute('id', id);
  f.setAttribute('x', '0'); f.setAttribute('y', '0');
  f.setAttribute('width', w); f.setAttribute('height', h);
  f.setAttribute('filterUnits', 'userSpaceOnUse');
  f.setAttribute('primitiveUnits', 'userSpaceOnUse');
  f.setAttribute('color-interpolation-filters', 'sRGB');
  const S = opt.scale;
  f.dataset.s = S;
  f.innerHTML = `
    <feImage href="${href}" x="0" y="0" width="${w}" height="${h}" preserveAspectRatio="none" result="map"/>
    <feDisplacementMap in="SourceGraphic" in2="map" scale="${S}" xChannelSelector="R" yChannelSelector="G" result="dr"/>
    <feColorMatrix in="dr" type="matrix" values="1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1 0" result="r"/>
    <feDisplacementMap in="SourceGraphic" in2="map" scale="${S * 1.08}" xChannelSelector="R" yChannelSelector="G" result="dg"/>
    <feColorMatrix in="dg" type="matrix" values="0 0 0 0 0 0 1 0 0 0 0 0 0 0 0 0 0 0 1 0" result="g"/>
    <feDisplacementMap in="SourceGraphic" in2="map" scale="${S * 1.16}" xChannelSelector="R" yChannelSelector="G" result="db"/>
    <feColorMatrix in="db" type="matrix" values="0 0 0 0 0 0 0 0 0 0 0 0 1 0 0 0 0 0 1 0" result="b"/>
    <feBlend in="r" in2="g" mode="screen" result="rg"/>
    <feBlend in="rg" in2="b" mode="screen"/>`;
  ensureSvg().appendChild(f);
  return f;
}

function setLens(filter, k) {
  const S = +filter.dataset.s;
  filter.querySelectorAll('feDisplacementMap').forEach((m, i) => m.setAttribute('scale', (S * (1 + i * 0.08) * k).toFixed(1)));
}

function initRefraction() {
  if (!canRefract()) return () => {};
  document.documentElement.classList.add('lg-refract');
  const state = new Map(); // el -> {filter, key}
  const list = isMobile() ? REFRACT.filter(([sel]) => MOBILE_REFRACT.has(sel)) : REFRACT;
  const apply = (el, opt) => {
    const w = Math.round(el.offsetWidth); const h = Math.round(el.offsetHeight);
    if (w < 8 || h < 8) return;
    const r = parseFloat(getComputedStyle(el).borderTopLeftRadius) || 0;
    const key = `${w}x${h}r${r}`;
    const old = state.get(el);
    if (old?.key === key) return;
    old?.filter.remove();
    const filter = makeFilter(w, h, r, opt);
    state.set(el, { filter, key });
    if (el.__lens && el.__lens !== 1) setLens(filter, el.__lens);
    const bf = `blur(${opt.blur}px) saturate(190%) url(#${filter.id})`;
    el.style.backdropFilter = bf;
    el.style.webkitBackdropFilter = bf;
  };
  const ro = new ResizeObserver((entries) => {
    entries.forEach((e) => { const o = e.target.__lgopt; if (o) apply(e.target, o); });
  });
  const scan = () => {
    list.forEach(([sel, opt]) => {
      document.querySelectorAll(sel).forEach((el) => {
        if (el.__lgopt) return;
        el.__lgopt = opt;
        apply(el, opt);
        ro.observe(el);
      });
    });
  };
  scan();
  // mercek: üstüne gelince kırılma %40 büyür, ayrılınca yay gibi geri döner
  const tweens = new Map();
  const lens = (el, to) => {
    cancelAnimationFrame(tweens.get(el));
    const from = el.__lens || 1; const t0 = performance.now();
    const tick = (now) => {
      const t = Math.min(1, (now - t0) / 420);
      const e = 1 - (1 - t) ** 3;
      el.__lens = from + (to - from) * e;
      const st = state.get(el); if (st) setLens(st.filter, el.__lens);
      if (t < 1) tweens.set(el, requestAnimationFrame(tick));
    };
    tweens.set(el, requestAnimationFrame(tick));
  };
  const glassOf = (n) => { while (n && n.nodeType === 1 && !n.__lgopt) n = n.parentElement; return n?.nodeType === 1 ? n : null; };
  const over = (e) => {
    const el = glassOf(e.target);
    if (!el || el.contains(e.relatedTarget)) return;
    lens(el, el.matches('.nav') ? 1.18 : 1.45);
  };
  const out = (e) => {
    const el = glassOf(e.target);
    if (!el || el.contains(e.relatedTarget)) return;
    lens(el, 1);
  };
  const hover = finePointer() && !reduce();
  if (hover) { document.addEventListener('pointerover', over, { passive: true }); document.addEventListener('pointerout', out, { passive: true }); }
  let pend = 0;
  const mo = new MutationObserver(() => { // sekme değişince yeni düğmeler gelebilir; kare başına bir tarama
    if (!pend) pend = requestAnimationFrame(() => { pend = 0; scan(); });
  });
  mo.observe(document.getElementById('root'), { childList: true, subtree: true });
  return () => {
    ro.disconnect(); mo.disconnect(); cancelAnimationFrame(pend);
    tweens.forEach((r) => cancelAnimationFrame(r));
    if (hover) { document.removeEventListener('pointerover', over); document.removeEventListener('pointerout', out); }
    state.forEach((s, el) => { s.filter.remove(); el.__lgopt = null; el.style.backdropFilter = ''; el.style.webkitBackdropFilter = ''; });
  };
}

// ---------- 2. eğilme ----------
const TILT = '.tile, .step, .fitem, .conn, .pcard, .fact';

function initTilt() {
  if (!finePointer() || reduce()) return () => {};
  const live = new Map(); // el -> {rx, ry, tx, ty, raf, on}
  const step = (el) => {
    const s = live.get(el);
    s.rx += (s.tx - s.rx) * 0.14;
    s.ry += (s.ty - s.ry) * 0.14;
    const lift = s.on ? -4 : 0;
    s.lift += (lift - s.lift) * 0.14;
    el.style.transform = `perspective(1000px) rotateX(${s.rx.toFixed(2)}deg) rotateY(${s.ry.toFixed(2)}deg) translateY(${s.lift.toFixed(2)}px)`;
    const done = !s.on && Math.abs(s.rx) < 0.02 && Math.abs(s.ry) < 0.02 && Math.abs(s.lift) < 0.05;
    if (done) {
      el.style.transform = '';
      el.classList.remove('tilting');
      live.delete(el);
      return;
    }
    s.raf = requestAnimationFrame(() => step(el));
  };
  const onMove = (e) => {
    const el = e.target.closest?.(TILT);
    live.forEach((s, other) => { if (other !== el) { s.on = false; s.tx = 0; s.ty = 0; } });
    if (!el) return;
    const r = el.getBoundingClientRect();
    const px = (e.clientX - r.left) / r.width - 0.5;
    const py = (e.clientY - r.top) / r.height - 0.5;
    const max = r.width > 520 ? 3 : 6; // geniş kartlar daha az döner
    let s = live.get(el);
    if (!s) {
      s = { rx: 0, ry: 0, tx: 0, ty: 0, lift: 0, on: true, raf: 0 };
      live.set(el, s);
      el.classList.add('tilting');
      s.raf = requestAnimationFrame(() => step(el));
    }
    s.on = true;
    s.tx = -py * max;
    s.ty = px * max;
  };
  const onLeave = () => live.forEach((s) => { s.on = false; s.tx = 0; s.ty = 0; });
  document.addEventListener('pointermove', onMove, { passive: true });
  document.documentElement.addEventListener('pointerleave', onLeave);
  return () => {
    document.removeEventListener('pointermove', onMove);
    document.documentElement.removeEventListener('pointerleave', onLeave);
    live.forEach((s, el) => { cancelAnimationFrame(s.raf); el.style.transform = ''; });
  };
}

// ---------- 3. belirme ----------
const REVEAL = '.head, .step, .tile, .conn, .pcard, .isteps, .iside, .qa, .finalbox, .scene, .fact, .help';

function initReveal() {
  if (reduce() || !('IntersectionObserver' in window)) return () => {};
  document.documentElement.classList.add('lq');
  const io = new IntersectionObserver((entries) => {
    entries.forEach((e) => {
      if (!e.isIntersecting) return;
      const el = e.target;
      io.unobserve(el);
      el.classList.add('in');
      const end = (ev) => {
        if (ev.target !== el || ev.propertyName !== 'transform') return;
        el.removeEventListener('transitionend', end);
        el.classList.remove('rv', 'in'); // bitince kendi geçişleri (fareyle yükselme vb.) geri gelir
        el.style.removeProperty('--rd');
      };
      el.addEventListener('transitionend', end);
      setTimeout(() => end({ target: el, propertyName: 'transform' }), 2200); // geçiş olmazsa da temizle
    });
  }, { rootMargin: '0px 0px -8% 0px', threshold: 0.08 });
  const mark = () => {
    const vh = window.innerHeight;
    const groups = new Map();
    document.querySelectorAll(REVEAL).forEach((el) => {
      if (el.__rv) return;
      el.__rv = true;
      if (el.getBoundingClientRect().top < vh * 0.92) return; // ilk ekrandakiler hemen görünür
      const p = el.parentElement;
      const i = groups.get(p) || 0;
      groups.set(p, i + 1);
      el.style.setProperty('--rd', `${Math.min(i, 5) * 80}ms`);
      el.classList.add('rv');
      io.observe(el);
    });
  };
  mark();
  return () => {
    io.disconnect();
    document.querySelectorAll('.rv').forEach((el) => el.classList.remove('rv', 'in'));
    document.querySelectorAll(REVEAL).forEach((el) => { el.__rv = false; });
  };
}

// ---------- 4. basma ----------
// Bütün düğmeler için tek motor. Yalnızca transform ve opacity değişir (ekran kartında çalışır, sayfa yeniden çizilmez).
//  - Basınca: düğme genişliğine göre içe göçer (geniş düğme az, küçük düğme çok), parmağın/imlecin altında ışık yayılır.
//  - Bırakınca: sıvı damla gibi hafifçe taşıp yerine oturur.
//  - Dokunmatikte basma 70 ms gecikmeli başlar: sayfayı kaydırırken düğmeler yanlışlıkla basılı görünmez.
//    Kaydırma başlarsa (pointercancel) ya da parmak düğmeden kayarsa basma sessizce geri alınır.
//  - Klavye: Boşluk basılı tutunca basılı kalır, Enter kısa bir basma oynatır.
//  - Masaüstünde büyük düğmeler imleci hafifçe izler (mıknatıs).
const PRESS = '.btn, .iconbtn, .copy, .ptabs button, .seg button, .srch-x';

function initPress() {
  const still = reduce();
  let cur = null; // { el, t, started, cancelled }
  const scaleOf = (el) => { const w = el.offsetWidth || 40; return Math.max(0.88, Math.min(0.97, 1 - 9 / w)); };

  const bloom = (el, x, y) => {
    const r = el.getBoundingClientRect();
    const size = Math.max(r.width, r.height) * 2.2;
    const b = document.createElement('span');
    b.className = 'lq-bloom';
    b.setAttribute('aria-hidden', 'true');
    b.style.cssText = `left:${(x ?? r.left + r.width / 2) - r.left}px;top:${(y ?? r.top + r.height / 2) - r.top}px;width:${size}px;height:${size}px`;
    el.appendChild(b);
    const a = b.animate(
      still ? [{ opacity: 0 }, { opacity: 1 }] : [{ opacity: 0, transform: 'translate(-50%,-50%) scale(.15)' }, { opacity: 1, transform: 'translate(-50%,-50%) scale(1)' }],
      { duration: 420, easing: 'cubic-bezier(.2,.7,.2,1)', fill: 'forwards' },
    );
    return { b, a };
  };
  const fadeBloom = (fx) => {
    if (!fx) return;
    const { b } = fx;
    const o = b.animate([{ opacity: getComputedStyle(b).opacity }, { opacity: 0 }], { duration: 380, easing: 'ease-out', fill: 'forwards' });
    o.onfinish = () => b.remove();
    setTimeout(() => b.remove(), 900); // ne olursa olsun temizle
  };

  const down = (el, x, y) => {
    el.__fx && fadeBloom(el.__fx);
    el.__fx = bloom(el, x, y);
    if (still) return;
    el.__rel?.cancel();
    el.__dn?.cancel();
    el.__dn = el.animate([{ scale: getComputedStyle(el).scale === 'none' ? '1' : getComputedStyle(el).scale }, { scale: String(scaleOf(el)) }],
      { duration: 140, easing: 'cubic-bezier(.3,.7,.4,1)', fill: 'forwards' });
  };
  const up = (el, ok) => {
    fadeBloom(el.__fx); el.__fx = null;
    if (still) return;
    const from = getComputedStyle(el).scale;
    const s = from === 'none' ? 1 : parseFloat(from);
    el.__dn?.cancel(); el.__dn = null;
    el.__rel?.cancel();
    // tıklandıysa sıvı taşma, iptal edildiyse sessizce geri dönüş
    const k = ok ? [s, 1 + (1 - s) * 0.45, 1 - (1 - s) * 0.18, 1 + (1 - s) * 0.06, 1] : [s, 1];
    el.__rel = el.animate(k.map((v) => ({ scale: String(v) })), { duration: ok ? 560 : 260, easing: ok ? 'cubic-bezier(.25,.6,.35,1)' : 'ease-out' });
    el.__rel.onfinish = () => { el.__rel = null; };
  };

  const onDown = (e) => {
    if (e.button !== 0) return;
    const el = e.target.closest?.(PRESS);
    if (!el || el.disabled || el.getAttribute('aria-disabled') === 'true') return;
    release(false);
    const c = { el, x: e.clientX, y: e.clientY, started: false, id: e.pointerId };
    cur = c;
    if (e.pointerType === 'touch') c.t = setTimeout(() => { if (cur === c) { c.started = true; down(el, c.x, c.y); } }, 70);
    else { c.started = true; down(el, c.x, c.y); }
  };
  const release = (ok) => {
    const c = cur; cur = null;
    if (!c) return;
    clearTimeout(c.t);
    if (c.started) up(c.el, ok);
    else if (ok) { down(c.el, c.x, c.y); requestAnimationFrame(() => up(c.el, true)); } // 70 ms'den kısa dokunuş: yine de tam bir basma oynat
  };
  const onUp = (e) => { if (cur && e.pointerId === cur.id) release(cur.el.contains(e.target)); };
  const onCancel = (e) => { if (cur && e.pointerId === cur.id) release(false); };
  const onMove = (e) => {
    if (!cur || e.pointerId !== cur.id) return;
    // dokunmatikte 10 px'ten fazla kayma kaydırma demektir; imleç düğmeden çıkarsa da basma bırakılır
    if (e.pointerType === 'touch' && !cur.started && Math.hypot(e.clientX - cur.x, e.clientY - cur.y) > 10) { clearTimeout(cur.t); cur = null; return; }
    const r = cur.el.getBoundingClientRect();
    if (e.clientX < r.left - 12 || e.clientX > r.right + 12 || e.clientY < r.top - 12 || e.clientY > r.bottom + 12) release(false);
  };
  let keyEl = null;
  const onKeyDown = (e) => {
    if (e.repeat) return;
    const el = e.target.closest?.(PRESS);
    if (!el || e.target !== el) return;
    if (e.key === ' ' && el.tagName === 'BUTTON') { keyEl = el; down(el); } else if (e.key === 'Enter') { down(el); setTimeout(() => up(el, true), 90); }
  };
  const onKeyUp = (e) => { if (e.key === ' ' && keyEl) { up(keyEl, true); keyEl = null; } };
  const onBlur = () => { release(false); if (keyEl) { up(keyEl, false); keyEl = null; } };

  // mıknatıs: büyük düğmeler imleci birkaç piksel izler
  const mag = new Map();
  const magTick = (el) => {
    const m = mag.get(el);
    m.x += (m.tx - m.x) * 0.18; m.y += (m.ty - m.y) * 0.18;
    el.style.translate = `${m.x.toFixed(2)}px ${m.y.toFixed(2)}px`;
    if (!m.on && Math.abs(m.x) + Math.abs(m.y) < 0.05) { el.style.translate = ''; mag.delete(el); return; }
    m.raf = requestAnimationFrame(() => magTick(el));
  };
  const onHover = (e) => {
    const el = e.target.closest?.('.btn-lg');
    mag.forEach((m, o) => { if (o !== el) { m.on = false; m.tx = 0; m.ty = 0; } });
    if (!el) return;
    const r = el.getBoundingClientRect();
    let m = mag.get(el);
    if (!m) { m = { x: 0, y: 0, tx: 0, ty: 0, on: true }; mag.set(el, m); m.raf = requestAnimationFrame(() => magTick(el)); }
    m.on = true;
    m.tx = Math.max(-5, Math.min(5, (e.clientX - (r.left + r.width / 2)) * 0.12));
    m.ty = Math.max(-4, Math.min(3, (e.clientY - (r.top + r.height / 2)) * 0.25)) - 1;
  };
  const magnet = finePointer() && !still;

  document.addEventListener('pointerdown', onDown, { passive: true });
  document.addEventListener('pointerup', onUp, { passive: true });
  document.addEventListener('pointercancel', onCancel, { passive: true });
  document.addEventListener('pointermove', onMove, { passive: true });
  document.addEventListener('keydown', onKeyDown);
  document.addEventListener('keyup', onKeyUp);
  window.addEventListener('blur', onBlur);
  document.addEventListener('visibilitychange', onBlur);
  if (magnet) document.addEventListener('pointermove', onHover, { passive: true });
  return () => {
    document.removeEventListener('pointerdown', onDown);
    document.removeEventListener('pointerup', onUp);
    document.removeEventListener('pointercancel', onCancel);
    document.removeEventListener('pointermove', onMove);
    document.removeEventListener('keydown', onKeyDown);
    document.removeEventListener('keyup', onKeyUp);
    window.removeEventListener('blur', onBlur);
    document.removeEventListener('visibilitychange', onBlur);
    if (magnet) document.removeEventListener('pointermove', onHover);
    mag.forEach((m, el) => { cancelAnimationFrame(m.raf); el.style.translate = ''; });
    document.querySelectorAll('.lq-bloom').forEach((b) => b.remove());
  };
}

// ---------- 5. ışık ve derinlik ----------
function initLight() {
  if (reduce()) return () => {};
  const bg = document.querySelector('.bgfx');
  const blob = bg?.querySelector('.bm');
  const par = bg?.querySelector('.bgp');
  if (!bg) return () => {};
  let tx = innerWidth * 0.7; let ty = innerHeight * 0.3; let x = tx; let y = ty;
  let sy = scrollY; let csy = sy;
  // ışık yönü: (lx, ly) birim vektör; varsayılan sol üstten
  const root = document.documentElement.style;
  let lgx = 0.7; let lgy = 0.7; let lx = lgx; let ly = lgy; let lastA = '';
  const setDir = (vx, vy) => {
    vx += 0.55; vy += 0.55; // hep biraz sol üstten gelsin
    const n = Math.hypot(vx, vy) || 1;
    lgx = vx / n; lgy = vy / n;
  };
  let raf = 0; let running = false;
  const fine = finePointer();
  const loop = () => {
    x += (tx - x) * 0.06; y += (ty - y) * 0.06;
    csy += (sy - csy) * 0.08;
    lx += (lgx - lx) * 0.1; ly += (lgy - ly) * 0.1;
    if (blob && fine) blob.style.transform = `translate3d(${(x).toFixed(1)}px,${(y).toFixed(1)}px,0) translate(-50%,-50%)`;
    if (par) par.style.transform = `translate3d(0,${(-csy * 0.06).toFixed(1)}px,0)`;
    const a = `${lx.toFixed(2)},${ly.toFixed(2)}`;
    if (a !== lastA) { // değişmedikçe stil yeniden hesaplanmaz
      lastA = a;
      root.setProperty('--lx', lx.toFixed(2));
      root.setProperty('--ly', ly.toFixed(2));
      root.setProperty('--la', `${Math.round(Math.atan2(lx, -ly) * 180 / Math.PI)}deg`);
    }
    if (Math.abs(tx - x) + Math.abs(ty - y) + Math.abs(sy - csy) + Math.abs(lgx - lx) + Math.abs(lgy - ly) < 0.3) { running = false; return; }
    raf = requestAnimationFrame(loop);
  };
  const kick = () => { if (!running && !document.hidden) { running = true; raf = requestAnimationFrame(loop); } };
  const onMove = (e) => {
    tx = e.clientX; ty = e.clientY;
    setDir((innerWidth / 2 - e.clientX) / innerWidth * 2.4, (innerHeight / 2 - e.clientY) / innerHeight * 2.4);
    kick();
  };
  const onScroll = () => { sy = scrollY; kick(); };
  // Android: telefon eğildikçe parıltı kayar (iOS izin istediği için orada kapalı)
  let lastO = 0;
  const onTilt = (e) => {
    if (e.gamma == null) return;
    const now = performance.now();
    if (now - lastO < 50) return;
    lastO = now;
    setDir(Math.max(-1, Math.min(1, -e.gamma / 35)), Math.max(-1, Math.min(1, -(e.beta - 50) / 35)));
    kick();
  };
  const tilt = !fine && 'DeviceOrientationEvent' in window && typeof DeviceOrientationEvent.requestPermission !== 'function';
  if (fine) {
    blob?.classList.add('on');
    document.addEventListener('pointermove', onMove, { passive: true });
  }
  if (tilt) window.addEventListener('deviceorientation', onTilt, { passive: true });
  window.addEventListener('scroll', onScroll, { passive: true });
  kick();
  return () => {
    cancelAnimationFrame(raf);
    document.removeEventListener('pointermove', onMove);
    window.removeEventListener('deviceorientation', onTilt);
    window.removeEventListener('scroll', onScroll);
  };
}

// ---------- 7. görünürlük ----------
// Duvar kağıtları ve hale yalnızca ekrandayken oynar; ekran dışındakiler durur.
function initPlay() {
  if (reduce() || !('IntersectionObserver' in window)) return () => {};
  const io = new IntersectionObserver((entries) => {
    entries.forEach((e) => e.target.classList.toggle('play', e.isIntersecting));
  }, { rootMargin: '80px 0px' });
  const scan = () => document.querySelectorAll('.tile .vis, .stage').forEach((el) => { if (!el.__play) { el.__play = true; io.observe(el); } });
  scan();
  const mo = new MutationObserver(scan);
  mo.observe(document.getElementById('root'), { childList: true, subtree: true });
  return () => { io.disconnect(); mo.disconnect(); document.querySelectorAll('.play').forEach((el) => { el.classList.remove('play'); el.__play = false; }); };
}

export function initLiquid() {
  const stops = [initRefraction(), initTilt(), initReveal(), initPress(), initLight(), initPlay()];
  return () => stops.forEach((s) => s());
}
