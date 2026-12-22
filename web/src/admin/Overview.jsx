import { Area, Bars, Columns } from './Charts.jsx';
import Icon from './Icon.jsx';
import { Card, Skeleton } from './ui.jsx';
import { ago, num, runState, safeUrl } from './util.js';

const STATE = { ok: ['Başarılı', 'check'], bad: ['Başarısız', 'x'], run: ['Sürüyor', 'clock'], skip: ['Atlandı', 'info'], none: ['Yok', 'info'] };

function Kpi({ icon, label, value, sub, loading }) {
  return (
    <div className="kpi">
      <span className="kpi-i"><Icon name={icon} /></span>
      <span className="kpi-l">{label}</span>
      {loading ? <Skeleton h={34} w="60%" /> : <b className="kpi-v">{value}</b>}
      {loading ? <Skeleton h={14} w="80%" /> : <small>{sub}</small>}
    </div>
  );
}

function Ext({ href, children }) {
  const u = safeUrl(href);
  return u ? <a href={u} target="_blank" rel="noreferrer">{children}</a> : <span>{children}</span>;
}

export default function Overview({ data: d, loading }) {
  const lt = d?.latest;
  const plat = Object.entries(d?.downloads?.byPlatform || {}).sort((a, b) => b[1] - a[1]).map(([label, value]) => ({ label, value }));
  const rels = (d?.releases || []).filter((r) => !r.draft).slice(0, 12).reverse().map((r) => ({ label: r.tag, value: r.downloads, date: r.date }));
  const total = d?.downloads?.total || 0;
  const run = d?.runs?.[0];
  const rs = runState(run);
  const siteOk = d?.site?.home === 200;
  const siteUnknown = d && d.site?.home == null;
  return (
    <div className="page">
      <div className="kpis">
        <Kpi loading={loading} icon="down" label="Toplam indirme" value={num(total)} sub={plat[0] ? `En çok ${plat[0].label} (%${Math.round((plat[0].value / Math.max(1, total)) * 100)})` : 'tüm sürümler'} />
        <Kpi loading={loading} icon="tag" label={`${lt?.tag || 'Son sürüm'} indirmesi`} value={num(lt?.downloads)} sub={lt ? `≈ bu sürümdeki cihaz · ${ago(lt.date)}` : '-'} />
        <Kpi loading={loading} icon="eye" label="GitHub ziyareti · 14 gün" value={d?.traffic ? num(d.traffic.views) : '-'} sub={d?.traffic ? `${num(d.traffic.uniques)} farklı kişi` : 'anahtarın izni yok'} />
        <Kpi loading={loading} icon="star" label="Yıldız" value={num(d?.repo?.stars)} sub={`${num(d?.repo?.forks)} çatal · ${num(d?.repo?.watchers)} izleyen`} />
      </div>

      <p className="note kpinote"><Icon name="info" size={14} />İndirme sayıları kişi sayısı değildir: GitHub her indirmeyi ayrı sayar, uygulamanın kendi içinden yapılan güncellemeler de dahil. Son sürümün indirmesi, o sürümü kuran cihaz sayısına yakındır.</p>

      <div className="health">
        <span className={`pill ${siteOk ? 'ok' : loading || siteUnknown ? '' : 'bad'}`}><Icon name={siteOk ? 'check' : siteUnknown ? 'info' : 'alert'} size={14} />Site {loading ? '…' : siteOk ? 'açık' : siteUnknown ? 'kontrol edilemedi' : 'sorunlu'}</span>
        <span className={`pill ${rs === 'ok' ? 'ok' : rs === 'bad' ? 'bad' : ''}`}><Icon name={STATE[rs][1]} size={14} />Son test: {loading ? '…' : STATE[rs][0]}</span>
        <span className={`pill ${d?.notice?.active ? 'ok' : ''}`}><Icon name="mega" size={14} />Duyuru {loading ? '…' : d?.notice?.active ? 'yayında' : 'yok'}</span>
        <span className="pill"><Icon name="commit" size={14} />Son sürümden beri {loading ? '…' : num(d?.sinceLatest?.length)} değişiklik</span>
      </div>

      <div className="g2">
        <Card title="Sürümlere göre indirme" icon="tag">
          {loading ? <Skeleton h={170} /> : <Columns rows={rels} />}
        </Card>
        <Card title="Platformlar" icon="down">
          {loading ? <Skeleton h={170} /> : <Bars rows={plat} highlight={plat[0]?.label} />}
        </Card>
      </div>

      <div className="g2">
        <Card title="GitHub sayfası ziyaretleri" icon="eye" action={d?.traffic && <span className="mut sm">{num(d.traffic.clones)} kod indirme</span>}>
          {loading ? <Skeleton h={170} /> : d?.traffic ? <Area days={d.traffic.days} /> : <p className="empty">GitHub anahtarına “Administration: okuma” izni verilirse görünür.</p>}
          <p className="note">Uygulama ve site kimseyi takip etmez; bu sayılar GitHub’ın kendi sayacı.</p>
        </Card>
        <Card title="Testler" icon="check">
          {loading ? <Skeleton h={170} /> : (
            <ul className="rows">
              {(d?.runs || []).slice(0, 6).map((r) => {
                const s = runState(r);
                return (
                  <li key={r.url || r.sha + r.date}>
                    <span className={`st ${s}`} title={STATE[s][0]}><Icon name={STATE[s][1]} size={13} /></span>
                    <span className="rt"><Ext href={r.url}>{r.title}</Ext><small>{r.name} · {r.sha}</small></span>
                    <span className="mut sm">{ago(r.date)}</span>
                  </li>
                );
              })}
              {!d?.runs?.length && <li className="empty">Veri yok.</li>}
            </ul>
          )}
        </Card>
      </div>

      <Card title="Açık sorunlar ve istekler" icon="bug">
        {loading ? <Skeleton h={60} /> : (
          <ul className="rows">
            {(d?.issues || []).map((i) => (
              <li key={i.n}>
                <span className="tagp">{i.pr ? 'İstek' : 'Sorun'} #{i.n}</span>
                <span className="rt"><Ext href={i.url}>{i.title}</Ext></span>
                <span className="mut sm">{ago(i.date)}</span>
              </li>
            ))}
            {!d?.issues?.length && <li className="empty">Açık sorun yok.</li>}
          </ul>
        )}
      </Card>
    </div>
  );
}
