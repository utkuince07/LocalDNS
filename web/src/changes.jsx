// Yenilikler sayfası: GitHub sürüm notlarından (derleme sırasında alınır)
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import Backdrop from './components/Backdrop.jsx';
import Footer from './components/Footer.jsx';
import Nav from './components/Nav.jsx';
import Icon from './components/Icons.jsx';
import { APP } from './data.js';
import { lang, locale, t } from './i18n.js';
import '@fontsource/space-grotesk/500.css';
import '@fontsource/space-grotesk/700.css';
import '@fontsource/inter/400.css';
import '@fontsource/inter/500.css';
import '@fontsource/inter/600.css';
import './styles/site.css';

// Kullanıcıyı ilgilendirmeyen satırlar (paket, CI, site, belge) gösterilmez
const SKIP = /^(Paketler|CI|E2E|README|MSIX|Site|Web sitesi|Belgeler|Kod imza|Sürüm:|Testler|Merge)\b/i;

export function parseNotes(body) {
  return body.split(/\r?\n/)
    .map((l) => l.match(/^\s*[-*]\s+(.+)$/)?.[1]?.trim())
    .filter((l) => l && !SKIP.test(l))
    .map((l) => l.replace(/\s*\(#\d+\)$/, '').replace(/^./, (c) => c.toLocaleUpperCase('tr')));
}

const REL = (import.meta.env.VITE_RELEASES || []).map((r) => ({ ...r, items: parseNotes(r.body) }));
const RELEASES_URL = APP.github ? `${APP.github}/releases` : '';

function fmtDate(iso) {
  if (!iso) return '';
  try { return new Date(iso).toLocaleDateString(locale, { day: 'numeric', month: 'long', year: 'numeric' }); } catch { return ''; }
}

function Changes() {
  return (
    <>
      <Backdrop />
      <a className="skip" href="#icerik">{t('İçeriğe geç', 'Skip to content')}</a>
      <Nav home={false} />
      <main id="icerik" className="chg-main">
        <div className="container">
          <div className="head">
            <span className="eyebrow">{t('Sürüm notları', 'Release notes')}</span>
            <h1>{t('Yenilikler', "What's new")}</h1>
            <p className="lead">
              {t('Her sürümde uygulamada neler değişti. Uygulama yeni sürümü kendisi bildirir; sağ üstteki ışık turuncu yanınca dokunman yeter.',
                'What changed in the app with each version. The app tells you when a new version is out; tap the light in the top right when it turns orange.')}
              {lang !== 'tr' && <><br /><small>Release notes are written in Turkish.</small></>}
            </p>
          </div>
          {REL.length === 0 && RELEASES_URL && (
            <p><a className="link" href={RELEASES_URL}>{t("Sürüm notlarını GitHub'da gör", 'See the release notes on GitHub')} <Icon name="arrow" size={15} /></a></p>
          )}
          <ol className="chg">
            {REL.map((r, i) => (
              <li key={r.tag} className="rel glass" id={r.tag}>
                <div className="rel-h">
                  <h2><a href={`#${r.tag}`}>{r.tag}</a></h2>
                  {i === 0 && <span className="new">{t('Son sürüm', 'Latest')}</span>}
                  <time dateTime={r.date}>{fmtDate(r.date)}</time>
                </div>
                {r.items.length > 0
                  ? <ul lang="tr">{r.items.map((x) => <li key={x}>{x}</li>)}</ul>
                  : <p>{t('Altyapı, belge ve site güncellemeleri.', 'Build, docs and website updates.')}</p>}
                <a className="link" href={r.url}>{t('İndirme dosyaları ve ayrıntılar', 'Downloads and details')} <Icon name="arrow" size={15} /></a>
              </li>
            ))}
          </ol>
          {REL.length > 0 && RELEASES_URL && <p className="allrel"><a className="link" href={RELEASES_URL}>{t('Bütün sürümler', 'All versions')} <Icon name="arrow" size={15} /></a></p>}
        </div>
      </main>
      <Footer base="./" />
    </>
  );
}

if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) document.documentElement.classList.add('lq');
document.documentElement.lang = lang;
if (lang === 'en') document.title = "LocalDNS: What's new";
createRoot(document.getElementById('root')).render(<StrictMode><Changes /></StrictMode>);
