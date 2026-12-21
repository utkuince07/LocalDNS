import { useState } from 'react';
import { api } from './api.js';
import Icon from './Icon.jsx';
import { Card, Confirm, useToast } from './ui.jsx';
import { ago, safeUrl } from './util.js';

const MAX = 280;

// Sitedeki duyuru çubuğunun birebir önizlemesi
function Preview({ n, lang = 'tr' }) {
  const text = (lang === 'en' && n.en) || n.tr;
  const link = safeUrl(n.link);
  return (
    <div className={`nprev ${n.level === 'warn' ? 'warn' : ''}`}>
      <b>{n.level === 'warn' ? (lang === 'en' ? 'Notice' : 'Uyarı') : (lang === 'en' ? 'News' : 'Duyuru')}</b>
      <span>{text || <i className="mut">Metin yazınca burada görünür.</i>}{link && <> <u>{lang === 'en' ? 'Details' : 'Ayrıntılar'}</u></>}</span>
      <Icon name="x" size={15} />
    </div>
  );
}

export default function NoticePage({ current, onChange, onAuth }) {
  const toast = useToast();
  const [f, setF] = useState({ level: 'info', tr: '', en: '', link: '' });
  const [busy, setBusy] = useState(false);
  const [ask, setAsk] = useState(null);
  const [lang, setLang] = useState('tr');
  const set = (k) => (e) => setF({ ...f, [k]: e.target.value });
  const linkBad = f.link.trim() && !safeUrl(f.link.trim());
  const ok = f.tr.trim() && !linkBad;

  async function send(body) {
    setBusy(true);
    try {
      const r = await api('notice', 'POST', body);
      onChange(r.notice);
      toast(r.notice.active ? 'Duyuru yayınlandı. Sitede 1–2 dakika içinde görünür.' : 'Duyuru kaldırıldı. Siteden 1–2 dakika içinde kalkar.');
      if (r.notice.active) setF({ level: 'info', tr: '', en: '', link: '' });
    } catch (x) { if (!onAuth(x)) toast(x.message, 'bad'); }
    finally { setBusy(false); setAsk(null); }
  }

  return (
    <div className="page">
      <div className="g2 top">
        <Card title="Yeni duyuru" icon="mega">
          <form className="form" onSubmit={(e) => { e.preventDefault(); if (ok) setAsk('pub'); }}>
            <div className="fld">
              <span>Tür</span>
              <div className="seg" role="radiogroup" aria-label="Duyuru türü">
                {[['info', 'Bilgi', 'info'], ['warn', 'Uyarı', 'alert']].map(([v, t, ic]) => (
                  <button key={v} type="button" role="radio" aria-checked={f.level === v} className={f.level === v ? 'on' : ''}
                    onClick={() => setF({ ...f, level: v })}><Icon name={ic} size={15} />{t}</button>
                ))}
              </div>
            </div>
            <label className="fld">
              <span>Türkçe metin <em className={f.tr.length > MAX - 30 ? 'warnc' : ''}>{f.tr.length}/{MAX}</em></span>
              <textarea value={f.tr} onChange={set('tr')} maxLength={MAX} rows={3} placeholder="Örnek: Yeni sürüm çıktı, uygulamanın içinden güncelleyebilirsin." />
            </label>
            <label className="fld">
              <span>İngilizce metin <em>isteğe bağlı</em></span>
              <textarea value={f.en} onChange={set('en')} maxLength={MAX} rows={2} placeholder="Boş kalırsa İngilizce okuyana da Türkçesi gösterilir." />
            </label>
            <label className="fld">
              <span>Bağlantı <em>isteğe bağlı</em></span>
              <input type="url" value={f.link} onChange={set('link')} placeholder="https://localdns.vercel.app/yenilikler.html" aria-invalid={Boolean(linkBad)} />
              {linkBad && <small className="err">Bağlantı https:// ile başlamalı.</small>}
            </label>
            <div className="acts">
              <button className="b" disabled={!ok || busy}><Icon name="mega" size={16} />Yayınla</button>
            </div>
          </form>
        </Card>

        <div className="stack">
          <Card title="Önizleme" icon="eye" action={
            <div className="seg sm" role="radiogroup" aria-label="Önizleme dili">
              {['tr', 'en'].map((l) => <button key={l} type="button" role="radio" aria-checked={lang === l} className={lang === l ? 'on' : ''} onClick={() => setLang(l)}>{l.toUpperCase()}</button>)}
            </div>}>
            <div className="sitebox"><div className="sitebar"><i /><i /><i /><span>localdns.vercel.app</span></div><Preview n={f} lang={lang} /><div className="siteghost"><i /><i /><i /></div></div>
          </Card>
          <Card title="Şu an yayında" icon="globe" action={current?.active && <span className="mut sm">{ago(current.id)}</span>}>
            {current?.active ? (
              <>
                <Preview n={current} />
                <div className="acts"><button type="button" className="b ghost danger-t" disabled={busy} onClick={() => setAsk('off')}><Icon name="x" size={16} />Duyuruyu kaldır</button></div>
              </>
            ) : <p className="empty">Yayında duyuru yok.</p>}
          </Card>
        </div>
      </div>

      <Confirm open={ask === 'pub'} title="Duyuru yayınlansın mı?" okText="Yayınla" busy={busy} onCancel={() => setAsk(null)}
        onOk={() => send({ active: true, level: f.level, tr: f.tr.trim(), en: f.en.trim(), link: f.link.trim() })}>
        <p>Sitedeki herkes görecek{current?.active ? ' ve şu anki duyurunun yerini alacak' : ''}.</p>
        <Preview n={f} />
      </Confirm>
      <Confirm open={ask === 'off'} title="Duyuru kaldırılsın mı?" okText="Kaldır" danger busy={busy} onCancel={() => setAsk(null)}
        onOk={() => send({ active: false })}>
        <p>Duyuru siteden 1–2 dakika içinde kalkar.</p>
      </Confirm>
    </div>
  );
}
