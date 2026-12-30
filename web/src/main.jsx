import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { keepScroll } from './keepScroll.js';
import App from './App.jsx';
import { lang } from './i18n.js';
import { seo } from './seo.js';
// Yazı tipleri siteyle birlikte gelir: üçüncü taraf (Google Fonts) isteği yok
import '@fontsource-variable/inter/opsz.css'; // iOS'taki gibi: büyük yazılarda "Display" kesimi kendiliğinden
import '@fontsource/jetbrains-mono/500.css';
import './styles/tokens.css';
import './styles/base.css';
import './styles/app-window.css';
import './styles/sections.css';
import './styles/glass.css';
import './styles/light.css';
import './styles/search.css';
import './styles/motion.css';
import './styles/guide.css';
import './styles/fresh.css';

// Sayfa dili: başlık, açıklama ve ekran okuyucular için
document.documentElement.lang = lang;
if (lang === 'en') {
  document.title = 'LocalDNS: open Discord and blocked sites without a VPN';
  document.querySelector('meta[name=description]')?.setAttribute('content', 'LocalDNS opens Discord and blocked sites without a VPN, blocks ads and updates itself. Free and open source for Windows, Android, Linux and macOS. No servers, no accounts.');
}
// Arama motorları: dile göre asıl adres, paylaşım etiketleri, uygulama ve SSS yapılandırılmış verisi
seo();

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
keepScroll();
