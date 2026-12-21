// Arama motorları için: sayfanın dile göre asıl adresi (canonical), paylaşım etiketleri ve yapılandırılmış veri
// (schema.org SoftwareApplication + FAQPage). Yalnızca sitedeki gerçek bilgiler: sürüm, işletim sistemleri, SSS.
import { lang, t } from './i18n.js';
import { APP, FAQ } from './data.js';

const SITE = 'https://localdns.vercel.app/';
const REPO = 'https://github.com/utkuince07/LocalDNS';

const meta = (sel, attr, v) => document.querySelector(sel)?.setAttribute(attr, v);

export function seo() {
  const url = lang === 'en' ? `${SITE}?lang=en` : SITE;
  meta('link[rel=canonical]', 'href', url);
  meta('meta[property="og:url"]', 'content', url);
  if (lang === 'en') {
    meta('meta[property="og:locale"]', 'content', 'en_US');
    meta('meta[property="og:locale:alternate"]', 'content', 'tr_TR');
    meta('meta[property="og:title"]', 'content', 'LocalDNS: open Discord and blocked sites without a VPN');
    meta('meta[property="og:description"]', 'content', 'Free and open source for Windows, Android, Linux and macOS. No servers, no accounts, no data collection.');
    meta('meta[property="og:image:alt"]', 'content', 'LocalDNS: open Discord and blocked sites without a VPN. The app window, connected.');
  }
  const app = {
    '@type': 'SoftwareApplication',
    name: 'LocalDNS',
    url: SITE,
    applicationCategory: 'UtilitiesApplication',
    operatingSystem: 'Windows 10, Windows 11, Android 7.0+, Linux, macOS 11+',
    description: t(
      "Discord'u ve erişim engelli siteleri VPN'siz açan, reklamları engelleyen açık kaynak uygulama. Sunucu yok, hesap yok, veri toplamaz.",
      'Open source app that opens Discord and blocked sites without a VPN and blocks ads. No servers, no accounts, no data collection.',
    ),
    inLanguage: lang,
    isAccessibleForFree: true,
    license: 'https://opensource.org/licenses/MIT',
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
    downloadUrl: `${REPO}/releases/latest`,
    codeRepository: REPO,
    image: `${SITE}og.png`,
  };
  if (APP.version) app.softwareVersion = APP.version;
  if (APP.released) app.datePublished = APP.released;
  const faq = {
    '@type': 'FAQPage',
    mainEntity: FAQ.filter((f) => typeof f.q === 'string' && typeof f.a === 'string')
      .map((f) => ({ '@type': 'Question', name: f.q, acceptedAnswer: { '@type': 'Answer', text: f.a } })),
  };
  const s = document.createElement('script');
  s.type = 'application/ld+json';
  s.textContent = JSON.stringify({ '@context': 'https://schema.org', '@graph': faq.mainEntity.length ? [app, faq] : [app] });
  document.head.appendChild(s);
}
