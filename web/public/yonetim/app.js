// LocalDNS yönetim sitesi. Bütün yetkili işler sunucuda (/api) yapılır; tarayıcıda gizli bilgi yoktur.
(() => {
  if (window.top !== window.self) { document.body.textContent = ''; return; } // başka sitenin içine gömülemez
  const $ = (i) => document.getElementById(i);
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const num = (n) => (n ?? 0).toLocaleString('tr-TR');
  const when = (iso) => { if (!iso) return ''; const d = (Date.now() - new Date(iso)) / 60000; if (d < 1) return 'az önce'; if (d < 60) return Math.round(d) + ' dk önce'; if (d < 1440) return Math.round(d / 60) + ' sa önce'; return new Date(iso).toLocaleDateString('tr-TR', { day: 'numeric', month: 'short' }); };
  const safeUrl = (u) => (/^https:\/\//.test(u || '') ? u : '');
  const VIEWS = ['durum', 'duyuru', 'surum'];
  let S = null, level = 'info', opened = false;

  async function api(path, method = 'GET', body) {
    const r = await fetch('/api/' + path, {
      method, credentials: 'same-origin', cache: 'no-store',
      headers: { 'X-LD-Admin': '1', ...(body ? { 'Content-Type': 'application/json' } : {}) },
      body: body ? JSON.stringify(body) : undefined,
    });
    let j = {};
    try { j = await r.json(); } catch { /* boş */ }
    if (r.status === 401 && path !== 'login') { lock(opened ? 'Oturumun süresi doldu, yeniden giriş yap.' : ''); throw new Error('Oturum yok'); }
    if (!r.ok) throw new Error(j.error || 'Sunucu hatası (' + r.status + ')');
    return j;
  }
  function msg(t, ok) { const m = $('msg'); m.hidden = !t; m.textContent = t || ''; m.style.borderColor = ok ? 'var(--ok)' : ''; }

  function lock(t) {
    $('lock').hidden = false;
    document.querySelector('header').inert = true; document.querySelector('main').inert = true;
    if (t) $('lockerr').textContent = t;
    $('pw1').value = ''; $('pw1').focus();
  }
  function open() {
    opened = true; $('lock').hidden = true; $('lockerr').textContent = '';
    document.querySelector('header').inert = false; document.querySelector('main').inert = false;
    load();
  }
  $('lockform').addEventListener('submit', async (e) => {
    e.preventDefault();
    $('lockgo').disabled = true; $('lockerr').textContent = '';
    try { await api('login', 'POST', { password: $('pw1').value }); open(); }
    catch (x) { $('lockerr').textContent = x.message; $('pw1').select(); }
    finally { $('lockgo').disabled = false; }
  });
  $('logout').addEventListener('click', async () => { try { await api('login', 'DELETE'); } catch { /* yok */ } location.reload(); });

  function route() {
    const v = VIEWS.includes(location.hash.slice(1)) ? location.hash.slice(1) : 'durum';
    VIEWS.forEach((x) => { $('v-' + x).hidden = x !== v; });
    document.querySelectorAll('nav a').forEach((a) => a.setAttribute('aria-current', a.getAttribute('href') === '#' + v ? 'page' : 'false'));
  }
  addEventListener('hashchange', route); route();

  function bars(el, rows) {
    const max = Math.max(1, ...rows.map((r) => r[1]));
    el.innerHTML = rows.length ? rows.map(([k, v]) => `<div class="bar"><span>${esc(k)}</span><i><i style="width:${(v / max) * 100}%"></i></i><em>${num(v)}</em></div>`).join('') : '<div class="empty">Veri yok.</div>';
  }
  function previewHtml(n) {
    const l = safeUrl(n.link);
    return `<div class="notice ${n.level === 'warn' ? 'warn' : ''}"><b>${n.level === 'warn' ? 'Uyarı' : 'Duyuru'}</b><span>${esc(n.tr || 'Metin yazınca burada görünür.')}${l ? ` <a href="${esc(l)}" rel="noreferrer">Ayrıntılar</a>` : ''}</span></div>`;
  }

  function render(d) {
    S = d;
    $('fresh').textContent = 'Güncellendi: ' + when(d.at);
    const lt = d.latest || {};
    const top = Object.entries(d.downloads?.byPlatform || {}).sort((a, b) => b[1] - a[1])[0];
    $('headline').textContent = `${num(d.downloads?.total)} indirme, en çok ${top ? top[0] : '-'}`;
    const run = (d.runs || [])[0];
    $('headsub').textContent = `Son sürüm ${lt.tag || '-'} (${when(lt.date)}). Sitede ${d.site?.home === 200 ? 'sorun yok' : 'sorun var'}; son test ${run?.conclusion === 'success' ? 'başarılı' : run?.status === 'completed' ? 'başarısız' : 'sürüyor'}.`;
    const k = [
      ['Toplam indirme', num(d.downloads?.total), 'tüm sürümler, kurulum dosyaları'],
      [`${lt.tag || 'Son sürüm'} indirmesi`, num(lt.downloads), 'yayınlanalı ' + when(lt.date)],
      ['GitHub ziyareti', d.traffic ? num(d.traffic.views) : '-', d.traffic ? `${num(d.traffic.uniques)} farklı kişi, 14 gün` : 'anahtarın izni yok'],
      ['Yıldız', num(d.repo?.stars), `${num(d.repo?.forks)} çatal`],
    ];
    $('kpis').innerHTML = k.map(([a, b, c]) => `<div class="card kpi"><span>${esc(a)}</span><b>${esc(b)}</b><small>${esc(c)}</small></div>`).join('');
    bars($('plat'), Object.entries(d.downloads?.byPlatform || {}).sort((a, b) => b[1] - a[1]));
    bars($('rels'), (d.releases || []).filter((r) => !r.draft).slice(0, 8).map((r) => [r.tag, r.downloads]));
    const cls = (r) => (r.status !== 'completed' ? 'run' : r.conclusion === 'success' ? 'ok' : r.conclusion === 'cancelled' || r.conclusion === 'skipped' ? '' : 'bad');
    $('runs').innerHTML = (d.runs || []).slice(0, 7).map((r) => `<li><span class="dot ${cls(r)}"></span><span class="t">${esc(r.name)} · ${safeUrl(r.url) ? `<a href="${esc(r.url)}" rel="noreferrer">${esc(r.title)}</a>` : esc(r.title)}</span><span class="m">${esc(when(r.date))}</span></li>`).join('') || '<li class="empty">Veri yok.</li>';
    const days = d.traffic?.days || [];
    const mx = Math.max(1, ...days.map((x) => x.n));
    $('spark').innerHTML = days.map((x) => `<i title="${esc(x.d)}: ${num(x.n)}" style="height:${(x.n / mx) * 100}%"></i>`).join('');
    $('trafsum').textContent = d.traffic ? `${num(d.traffic.views)} görüntüleme, ${num(d.traffic.clones)} kod indirme. Uygulama ve site kimseyi takip etmez; bu sayılar GitHub'ın kendi sayacı.` : 'GitHub anahtarına "Administration: okuma" izni verilirse görünür.';
    $('issues').innerHTML = (d.issues || []).map((i) => `<li><span class="pill">${i.pr ? 'İstek' : 'Sorun'} #${esc(i.n)}</span><span class="t">${safeUrl(i.url) ? `<a href="${esc(i.url)}" rel="noreferrer">${esc(i.title)}</a>` : esc(i.title)}</span><span class="m">${esc(when(i.date))}</span></li>`).join('') || '<li class="empty">Açık sorun yok.</li>';
    const st = (c) => (c === 200 ? ['ok', 'Açık'] : ['bad', c ? 'Hata ' + c : 'Ulaşılamadı']);
    $('site').innerHTML = [['Ana sayfa', d.site?.home], ['Yenilikler', d.site?.news]].map(([n, c]) => { const [k2, t] = st(c); return `<li><span class="dot ${k2}"></span><span class="t">${n}</span><span class="m">${t}</span></li>`; }).join('')
      + `<li><span class="dot ${d.notice?.active ? 'ok' : ''}"></span><span class="t">Duyuru</span><span class="m">${d.notice?.active ? 'yayında' : 'yok'}</span></li>`;
    $('relhead').textContent = `Son sürüm ${lt.tag || '-'}. O zamandan beri ${num(d.sinceLatest?.length)} değişiklik var.`;
    $('since').innerHTML = (d.sinceLatest || []).slice().reverse().map((c) => `<li><span class="t">${esc(c.msg)}</span><span class="m">${esc(when(c.date))}</span></li>`).join('') || '<li class="empty">Son sürümden beri değişiklik yok.</li>';
    if (!$('rver').value && /^v\d+\.\d+\.\d+$/.test(lt.tag || '')) { const p = lt.tag.slice(1).split('.').map(Number); p[2]++; $('rver').value = p.join('.'); }
    $('ncur').innerHTML = d.notice?.active ? previewHtml(d.notice) : '<div class="empty">Yayında duyuru yok.</div>';
  }

  async function load() {
    $('refresh').disabled = true; $('headsub').textContent = 'Yükleniyor…';
    try { render(await api('status')); msg(''); }
    catch (x) { if (x.message !== 'Oturum yok') { msg(x.message); $('headsub').textContent = 'Bilgiler alınamadı.'; } }
    finally { $('refresh').disabled = false; }
  }
  $('refresh').addEventListener('click', load);

  // duyuru
  function prev() { $('nprev').innerHTML = previewHtml({ level, tr: $('ntr').value, link: $('nlink').value }); }
  $('nlevel').addEventListener('click', (e) => { const b = e.target.closest('button'); if (!b) return; level = b.dataset.v; $('nlevel').querySelectorAll('button').forEach((x) => x.setAttribute('aria-pressed', x === b)); prev(); });
  ['ntr', 'nlink'].forEach((i) => $(i).addEventListener('input', prev)); prev();
  async function notice(body, btn) {
    btn.disabled = true;
    try {
      const r = await api('notice', 'POST', body);
      msg(r.notice.active ? 'Duyuru yayınlandı. Sitede 1–2 dakika içinde görünür.' : 'Duyuru kaldırıldı. Siteden 1–2 dakika içinde kalkar.', true);
      if (S) { S.notice = r.notice; $('ncur').innerHTML = r.notice.active ? previewHtml(r.notice) : '<div class="empty">Yayında duyuru yok.</div>'; }
    } catch (x) { msg(x.message); }
    finally { btn.disabled = false; }
  }
  $('nform').addEventListener('submit', (e) => {
    e.preventDefault();
    const tr = $('ntr').value.trim(), link = $('nlink').value.trim();
    if (!tr) { $('ntr').focus(); return; }
    if (link && !safeUrl(link)) { $('nlink').focus(); return; }
    notice({ active: true, level, tr, en: $('nen').value.trim(), link }, $('npub'));
  });
  $('noff').addEventListener('click', () => { if (confirm('Yayındaki duyuru kaldırılsın mı?')) notice({ active: false }, $('noff')); });

  // sürüm
  $('rfill').addEventListener('click', () => {
    const skip = /^(CI|Test|Site|README|Paketler|Ekran|Belge|Tanıtım|Yönetim|Duyuru|Gereksiz|Merge|Bump)/i;
    const items = (S?.sinceLatest || []).map((c) => c.msg).filter((m) => !skip.test(m));
    $('rnotes').value = items.length ? items.map((m) => '- ' + m).join('\n') : '';
    if (!items.length) msg('Son sürümden beri kullanıcıyı ilgilendiren bir değişiklik bulunamadı; notları kendin yaz.');
  });
  $('rform').addEventListener('submit', async (e) => {
    e.preventDefault();
    const version = $('rver').value.trim().replace(/^v/, ''), notes = $('rnotes').value.trim();
    if (!/^\d+\.\d+\.\d+$/.test(version)) { $('rver').focus(); return; }
    if (!notes) { $('rnotes').focus(); return; }
    if (!confirm(`v${version} sürümü yayınlansın mı? Bu geri alınamaz.`)) return;
    $('rpub').disabled = true;
    try { const r = await api('release', 'POST', { version, notes }); msg(`v${version} yayınlandı. Dosyalar 20–30 dakikada eklenir: ${r.url}`, true); }
    catch (x) { msg(x.message); }
    finally { $('rpub').disabled = false; }
  });

  // açılış: oturum varsa doğrudan aç
  fetch('/api/health', { cache: 'no-store' }).then((r) => r.json()).then((h) => {
    if (!h.configured) { $('locklead').textContent = 'Yönetim sitesi henüz kurulmadı: Vercel ayarlarına şifre ve GitHub anahtarı eklenmeli.'; $('lockgo').disabled = true; return; }
    api('status').then((d) => { open2(d); }, () => lock());
  }, () => { $('locklead').textContent = 'Sunucuya ulaşılamadı.'; });
  function open2(d) { opened = true; $('lock').hidden = true; document.querySelector('header').inert = false; document.querySelector('main').inert = false; render(d); }
})();
