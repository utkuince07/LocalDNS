// LocalDNS yönetim sitesi (/yonetim/). Bütün yetkili işler sunucuda (/api); tarayıcıda gizli bilgi yoktur.
import { StrictMode, useCallback, useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import '@fontsource/inter/400.css';
import '@fontsource/inter/500.css';
import '@fontsource/inter/600.css';
import '@fontsource/inter/700.css';
import './admin.css';
import { AuthError, api } from './api.js';
import Icon from './Icon.jsx';
import Login from './Login.jsx';
import NoticePage from './NoticePage.jsx';
import Overview from './Overview.jsx';
import ReleasePage from './ReleasePage.jsx';
import { ToastHost, useToast } from './ui.jsx';
const clock = (iso) => new Date(iso).toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' });

const VIEWS = [
  { id: 'genel', title: 'Genel bakış', icon: 'grid', sub: 'İndirmeler, testler ve ziyaretler' },
  { id: 'duyuru', title: 'Duyuru', icon: 'mega', sub: 'Sitenin üstünde görünen kısa mesaj' },
  { id: 'surum', title: 'Sürüm', icon: 'rocket', sub: 'Yeni sürüm hazırla ve yayınla' },
];
const fromHash = () => (VIEWS.find((v) => v.id === location.hash.slice(1)) || VIEWS[0]).id;

function useView() {
  const [v, setV] = useState(fromHash);
  useEffect(() => {
    const on = () => setV(fromHash());
    addEventListener('hashchange', on);
    return () => removeEventListener('hashchange', on);
  }, []);
  return v;
}

function Shell({ initial, onLock }) {
  const toast = useToast();
  const view = useView();
  const [data, setData] = useState(initial || null);
  const [loading, setLoading] = useState(false);
  const onAuth = useCallback((x) => { if (x instanceof AuthError) { onLock('Oturumun süresi doldu, yeniden giriş yap.'); return true; } return false; }, [onLock]);
  const load = useCallback(async () => {
    setLoading(true);
    try { setData(await api('status')); }
    catch (x) { if (!onAuth(x)) toast(x.message, 'bad'); }
    finally { setLoading(false); }
  }, [onAuth, toast]);
  const cur = VIEWS.find((v) => v.id === view);
  async function logout() { try { await api('login', 'DELETE'); } catch { /* yok */ } onLock(''); }

  return (
    <div className="shell">
      <aside className="side">
        <div className="brand"><span className="logo"><Icon name="globe" size={18} /></span><span>LocalDNS<small>yönetim</small></span></div>
        <nav aria-label="Bölümler">
          {VIEWS.map((v) => (
            <a key={v.id} href={`#${v.id}`} aria-current={view === v.id ? 'page' : undefined}><Icon name={v.icon} />{v.title}</a>
          ))}
        </nav>
        <div className="side-f">
          <a href="/" target="_blank" rel="noreferrer"><Icon name="ext" />Siteyi aç</a>
          <button type="button" onClick={logout}><Icon name="out" />Çıkış</button>
        </div>
      </aside>
      <div className="main">
        <header className="top">
          <div><h1>{cur.title}</h1><p className="mut">{cur.sub}</p></div>
          <div className="top-r">
            {data && <span className="mut sm upd">Güncellendi {clock(data.at)}</span>}
            <button type="button" className={`b ghost icon ${loading ? 'spin' : ''}`} onClick={load} disabled={loading} aria-label="Yenile" title="Yenile"><Icon name="refresh" /></button>
            <button type="button" className="b ghost icon mob" onClick={logout} aria-label="Çıkış" title="Çıkış"><Icon name="out" /></button>
          </div>
        </header>
        {view === 'genel' && <Overview data={data} loading={loading && !data} />}
        {view === 'duyuru' && <NoticePage current={data?.notice} onAuth={onAuth} onChange={(n) => setData((d) => d && { ...d, notice: n })} />}
        {view === 'surum' && <ReleasePage data={data} loading={loading && !data} onAuth={onAuth} onDone={load} />}
      </div>
    </div>
  );
}

function App() {
  const [state, setState] = useState({ phase: 'check', msg: '' });
  useEffect(() => {
    const ac = new AbortController();
    fetch('/api/health', { cache: 'no-store', signal: ac.signal }).then((r) => r.json()).then((h) => {
      if (!h.configured) return setState({ phase: 'unconfigured' });
      // oturum hâlâ geçerliyse doğrudan aç
      return api('status').then((data) => setState({ phase: 'open', data }), () => setState({ phase: 'locked' }));
    }, (e) => { if (e.name !== 'AbortError') setState({ phase: 'offline' }); });
    return () => ac.abort();
  }, []);
  const onLock = useCallback((msg) => setState({ phase: 'locked', msg }), []);
  if (state.phase === 'check') return <div className="boot" aria-busy="true"><span className="spinner" /></div>;
  if (state.phase === 'open') return <Shell initial={state.data} onLock={onLock} />;
  return <Login unconfigured={state.phase === 'unconfigured'} offline={state.phase === 'offline'} note={state.msg} onOpen={() => api('status').then((data) => setState({ phase: 'open', data }), () => setState({ phase: 'open', data: null }))} />;
}

if (window.top !== window.self) document.body.textContent = ''; // başka bir sitenin içine gömülemez
else createRoot(document.getElementById('root')).render(<StrictMode><ToastHost><App /></ToastHost></StrictMode>);
