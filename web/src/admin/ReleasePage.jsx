import { useMemo, useState } from 'react';
import { api } from './api.js';
import Icon from './Icon.jsx';
import { Card, Confirm, Skeleton, useToast } from './ui.jsx';
import { ago, nextVersions, notesFrom, safeUrl, userFacing, validVersion } from './util.js';

// Notların kullanıcıya nasıl görüneceği: "- " ile başlayan satırlar madde olur
function NotesPreview({ text }) {
  const seen = {};
  const lines = text.split('\n').map((l) => l.trim()).filter(Boolean).map((l) => { seen[l] = (seen[l] || 0) + 1; return { l, k: `${l}#${seen[l]}` }; });
  if (!lines.length) return <p className="empty">Notlar burada görünür.</p>;
  return (
    <div className="notes">
      {lines.map(({ l, k }) => (/^[-*•]\s+/.test(l) ? <p key={k} className="li">{l.replace(/^[-*•]\s+/, '')}</p> : <p key={k}>{l}</p>))}
    </div>
  );
}

export default function ReleasePage({ data: d, loading, onAuth, onDone }) {
  const toast = useToast();
  const since = useMemo(() => (d?.sinceLatest || []).slice().reverse(), [d]);
  const nv = nextVersions(d?.latest?.tag);
  const [ver, setVer] = useState('');
  const [notes, setNotes] = useState('');
  const [picked, setPicked] = useState(null);
  const [ask, setAsk] = useState(false);
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(null);
  const version = ver || nv?.patch || '';
  const sel = picked ?? new Set(since.filter((c) => userFacing(c.msg)).map((c) => c.sha));
  const toggle = (sha) => { const s = new Set(sel); if (s.has(sha)) s.delete(sha); else s.add(sha); setPicked(s); };
  const fill = () => setNotes(notesFrom(since.filter((c) => sel.has(c.sha)).map((c) => c.msg)));
  const ok = validVersion(version) && notes.trim();

  async function publish() {
    setBusy(true);
    try {
      const r = await api('release', 'POST', { version, notes: notes.trim() });
      setDone(r); setNotes(''); setVer(''); setPicked(null); onDone();
      toast(`${r.tag} yayınlandı. Dosyalar 20–30 dakikada eklenir.`);
    } catch (x) { if (!onAuth(x)) toast(x.message, 'bad'); }
    finally { setBusy(false); setAsk(false); }
  }

  return (
    <div className="page">
      {done && (
        <div className="banner ok">
          <Icon name="rocket" />
          <div><b>{done.tag} yayınlandı.</b> Windows, Android, Linux ve macOS dosyaları şimdi derleniyor; 20–30 dakika içinde sürüme eklenir.</div>
          {safeUrl(done.url) && <a className="b ghost sm" href={done.url} target="_blank" rel="noreferrer">GitHub’da aç<Icon name="ext" size={14} /></a>}
        </div>
      )}
      <div className="g2 top">
        <Card title="Son sürümden sonraki değişiklikler" icon="commit"
          action={!loading && <span className="mut sm">{d?.latest?.tag} · {ago(d?.latest?.date)}</span>}>
          {loading ? <Skeleton h={220} /> : since.length ? (
            <>
              <p className="mut sm hint">Notlara girecekleri seç. Site, test ve belge değişiklikleri baştan seçili değil.</p>
              <ul className="checks">
                {since.map((c) => (
                  <li key={c.sha}>
                    <label>
                      <input type="checkbox" checked={sel.has(c.sha)} onChange={() => toggle(c.sha)} />
                      <span className="rt">{c.msg}<small>{c.sha} · {ago(c.date)}</small></span>
                    </label>
                  </li>
                ))}
              </ul>
              <div className="acts"><button type="button" className="b ghost" onClick={fill} disabled={!sel.size}><Icon name="sparkle" size={16} />Seçilenlerden not yaz ({sel.size})</button></div>
            </>
          ) : <p className="empty">Son sürümden beri değişiklik yok.</p>}
        </Card>

        <Card title="Yeni sürüm" icon="rocket">
          <form className="form" onSubmit={(e) => { e.preventDefault(); if (ok) setAsk(true); }}>
            <div className="fld">
              <span>Sürüm numarası</span>
              {nv && (
                <div className="seg" role="radiogroup" aria-label="Sürüm türü">
                  {[['patch', 'Küçük düzeltme'], ['minor', 'Yeni özellik'], ['major', 'Büyük değişiklik']].map(([k, t]) => (
                    <button key={k} type="button" role="radio" aria-checked={version === nv[k]} className={version === nv[k] ? 'on' : ''}
                      onClick={() => setVer(nv[k])}>{t}<small>v{nv[k]}</small></button>
                  ))}
                </div>
              )}
              <input value={version} onChange={(e) => setVer(e.target.value.trim())} inputMode="decimal" aria-label="Sürüm numarası"
                aria-invalid={!validVersion(version)} placeholder="2.0.44" />
              {!validVersion(version) && <small className="err">2.0.44 gibi üç sayı olmalı.</small>}
            </div>
            <label className="fld">
              <span>Notlar <em>kullanıcıların göreceği metin</em></span>
              <textarea rows={8} value={notes} onChange={(e) => setNotes(e.target.value)} placeholder={'- Yeni: …\n- Düzeltme: …'} />
            </label>
            <div className="fld"><span>Önizleme</span><div className="pbox"><b>LocalDNS v{version || '?'}</b><NotesPreview text={notes} /></div></div>
            <div className="acts">
              <button className="b" disabled={!ok || busy}><Icon name="rocket" size={16} />Sürümü yayınla</button>
            </div>
            <p className="note"><Icon name="info" size={14} /> Yayınlanınca dosyalar kendiliğinden derlenip eklenir. Geri alınamaz.</p>
          </form>
        </Card>
      </div>

      <Confirm open={ask} title={`v${version} yayınlansın mı?`} okText="Evet, yayınla" busy={busy} onCancel={() => setAsk(false)} onOk={publish}>
        <p>Bu işlem <b>geri alınamaz</b>. Kullanıcılar uygulamanın içinden bu sürüme güncellenebilecek.</p>
        <div className="pbox"><b>LocalDNS v{version}</b><NotesPreview text={notes} /></div>
      </Confirm>
    </div>
  );
}
