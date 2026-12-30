// Yenilikler sayfası: GitHub sürüm notlarından (derleme sırasında alınır)
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { keepScroll } from './keepScroll.js';
import Backdrop from './components/Backdrop.jsx';
import Footer from './components/Footer.jsx';
import Icon from './components/Icons.jsx';
import Nav from './components/Nav.jsx';
import Notice from './components/Notice.jsx';
import { APP } from './data.js';
import { parseNotes } from './notes.js';
import { lang, locale, t } from './i18n.js';
import '@fontsource-variable/red-hat-display/wght.css';
import '@fontsource-variable/figtree/wght.css';
import './styles/tokens.css';
import './styles/base.css';
import './styles/nav.css';
import './styles/sections.css';
import './styles/search.css';
import './styles/motion.css';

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
      <Nav home={false} />
      <Notice />
      <main id="icerik">
        <header className="pad chgh f-teal"><div className="wrap">
          <h1>{t('Yenilikler', "What's new")}</h1>
          <p className="lead mt">
            {t('Her sürümde uygulamada neler değişti. Uygulama yeni sürümü kendisi bildirir; sağ üstteki ışık turuncu yanınca dokunman yeter.',
              'What changed in the app with each version. The app tells you when a new version is out; tap the light in the top right when it turns orange.')}
            {lang !== 'tr' && <><br /><small>Release notes are written in Turkish.</small></>}
          </p>
        </div></header>
        <div className="pad"><div className="wrap">
          {REL.length === 0 && RELEASES_URL && (
            <p className="mt"><a href={RELEASES_URL}>{t("Sürüm notlarını GitHub'da gör", 'See the release notes on GitHub')}</a></p>
          )}
          <ol className="chg">
            {REL.map((r, i) => (
              <li key={r.tag} id={r.tag}>
                <div>
                  <h2><a href={`#${r.tag}`}>{r.tag}</a></h2>
                  <time dateTime={r.date}>{fmtDate(r.date)}</time>
                  {i === 0 && <span className="chgnew">{t('Son sürüm', 'Latest')}</span>}
                </div>
                <div>
                {r.items.length > 0
                  ? <ul lang="tr">{r.items.map((x) => <li key={x}>{x}</li>)}</ul>
                  : <p>{t('Altyapı, belge ve site güncellemeleri.', 'Build, docs and website updates.')}</p>}
                <a className="chgl" href={r.url}>{t('İndirme dosyaları ve ayrıntılar', 'Downloads and details')} <Icon name="arrow" size={15} /></a>
                </div>
              </li>
            ))}
          </ol>
          {REL.length > 0 && RELEASES_URL && <p className="mt"><a href={RELEASES_URL}>{t('Bütün sürümler', 'All versions')} <Icon name="arrow" size={15} /></a></p>}
        </div></div>
      </main>
      <Footer base="./" />
    </>
  );
}

document.documentElement.lang = lang;
if (lang === 'en') document.title = "LocalDNS: What's new";
createRoot(document.getElementById('root')).render(<StrictMode><Changes /></StrictMode>);
keepScroll();
