// Yenilikler sayfası: GitHub sürüm notlarından (derleme sırasında alınır)
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import Backdrop from './components/Backdrop.jsx';
import Footer from './components/Footer.jsx';
import Icon from './components/Icons.jsx';
import { APP } from './data.js';
import { LANGS, lang, locale, setLang, t } from './i18n.js';
import '@fontsource/space-grotesk/500.css';
import '@fontsource/space-grotesk/700.css';
import '@fontsource/inter/400.css';
import '@fontsource/inter/500.css';
import '@fontsource/inter/600.css';
import './styles/tokens.css';
import './styles/base.css';
import './styles/sections.css';
import './styles/glass.css';
import './styles/light.css';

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
  const other = LANGS.find(([id]) => id !== lang);
  return (
    <>
      <Backdrop />
      <nav className="nav chgnav" aria-label={t('Ana menü', 'Main menu')}>
        <div className="wrap navin">
          <a className="brand" href="./"><span className="logo"><Icon name="node" size={19} strokeWidth={2.2} /></span>LocalDNS</a>
          <div className="links"><a href="./">{t('Ana sayfa', 'Home')}</a><a href="./#kurulum">{t('Kurulum', 'Install')}</a></div>
          <button className="themeb langb" onClick={() => setLang(other[0])} lang={other[0]}
            aria-label={other[0] === 'en' ? 'Switch to English' : 'Türkçeye geç'} title={other[1]}>
            <Icon name="globe" size={18} /><span>{lang.toUpperCase()}</span>
          </button>
          <a className="btn sm" href="./#kurulum"><Icon name="down" size={18} />{t('İndir', 'Download')}</a>
        </div>
      </nav>
      <main id="icerik" className="band chgp">
        <div className="wrap chgw">
          <h1>{t('Yenilikler', "What's new")}</h1>
          <p className="lead mt">
            {t('Her sürümde uygulamada neler değişti. Uygulama yeni sürümü kendisi bildirir; sağ üstteki ışık turuncu yanınca dokunman yeter.',
              'What changed in the app with each version. The app tells you when a new version is out; tap the light in the top right when it turns orange.')}
            {lang !== 'tr' && <><br /><small>Release notes are written in Turkish.</small></>}
          </p>
          {REL.length === 0 && RELEASES_URL && (
            <p className="mt"><a href={RELEASES_URL}>{t("Sürüm notlarını GitHub'da gör", 'See the release notes on GitHub')}</a></p>
          )}
          <ol className="chg">
            {REL.map((r, i) => (
              <li key={r.tag} className="card" id={r.tag}>
                <div className="chgh">
                  <h2><a href={`#${r.tag}`}>{r.tag}</a></h2>
                  {i === 0 && <span className="chgnew">{t('Son sürüm', 'Latest')}</span>}
                  <time dateTime={r.date}>{fmtDate(r.date)}</time>
                </div>
                {r.items.length > 0
                  ? <ul lang="tr">{r.items.map((x) => <li key={x}>{x}</li>)}</ul>
                  : <p>{t('Altyapı, belge ve site güncellemeleri.', 'Build, docs and website updates.')}</p>}
                <a className="chgl" href={r.url}>{t('İndirme dosyaları ve ayrıntılar', 'Downloads and details')} <Icon name="arrow" size={15} /></a>
              </li>
            ))}
          </ol>
          {REL.length > 0 && RELEASES_URL && <p className="mt"><a href={RELEASES_URL}>{t('Bütün sürümler', 'All versions')} <Icon name="arrow" size={15} /></a></p>}
        </div>
      </main>
      <Footer base="./" />
    </>
  );
}

document.documentElement.lang = lang;
if (lang === 'en') document.title = "LocalDNS: What's new";
createRoot(document.getElementById('root')).render(<StrictMode><Changes /></StrictMode>);
