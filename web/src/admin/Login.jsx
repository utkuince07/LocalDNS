import { useState } from 'react';
import { api } from './api.js';
import Icon from './Icon.jsx';

export default function Login({ unconfigured, offline, note, onOpen }) {
  const [pw, setPw] = useState('');
  const [show, setShow] = useState(false);
  const [err, setErr] = useState(note || '');
  const [busy, setBusy] = useState(false);
  const blocked = unconfigured || offline;
  async function submit(e) {
    e.preventDefault();
    if (!pw || busy) return;
    setBusy(true); setErr('');
    try { await api('login', 'POST', { password: pw }); onOpen(); }
    catch (x) { setErr(x.message); setPw(''); }
    finally { setBusy(false); }
  }
  return (
    <main className="login">
      <form className="login-card" onSubmit={submit}>
        <div className="mark"><Icon name="lock" size={22} /></div>
        <h1>LocalDNS yönetim</h1>
        <p className="mut">
          {unconfigured ? 'Yönetim sitesi henüz kurulmadı: Vercel ayarlarına şifre ve GitHub anahtarı eklenmeli.'
            : offline ? 'Sunucuya ulaşılamadı. Bağlantını kontrol edip sayfayı yenile.'
              : 'Devam etmek için yönetim şifreni yaz.'}
        </p>
        {!blocked && (
          <>
            <label className="fld">
              <span>Şifre</span>
              <span className="pw">
                <input type={show ? 'text' : 'password'} value={pw} onChange={(e) => setPw(e.target.value)}
                  autoComplete="current-password" aria-invalid={Boolean(err)} aria-describedby="lerr" />
                <button type="button" onClick={() => setShow(!show)} aria-label={show ? 'Şifreyi gizle' : 'Şifreyi göster'}>
                  <Icon name={show ? 'eyeoff' : 'eye'} />
                </button>
              </span>
            </label>
            <button className="b wide" disabled={busy || !pw}>{busy ? 'Kontrol ediliyor…' : 'Giriş yap'}</button>
            <p className="err" id="lerr" role="alert">{err}</p>
          </>
        )}
      </form>
      <p className="foot">Bu sayfa yalnızca site sahibi içindir.</p>
    </main>
  );
}
