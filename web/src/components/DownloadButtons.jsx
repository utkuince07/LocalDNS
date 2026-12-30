import OsIcon from './OsIcon.jsx';
import { goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// Dört sistemin indirme düğmeleri: ziyaretçinin cihazına uygun olan tam genişlikte öne çıkar, diğerleri altında.
// Sayfanın üstünde ve altında aynı bileşen kullanılır; yeni bir sistem eklenince ikisi birden güncellenir.
// Düğmeler dosyayı indirmez: sayfa o sistemin kurulum bölümüne iner, dosya oradaki düğmeyle indirilir
function Btn({ b, cls, children }) {
  return <a className={cls} href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(b.os); }}>{children}</a>;
}

export default function DownloadButtons({ dark = false }) {
  const d = myDownload();
  const all = [
    { os: 'windows', label: 'Windows' },
    { os: 'android', label: 'Android' },
    { os: 'linux', label: 'Linux' },
    { os: 'mac', label: 'macOS' },
  ];
  const main = all.find((x) => x.os === d.os) || all[0];
  const alts = all.filter((x) => x !== main);
  const alt = dark ? 'btn big dark' : 'btn big ghost';
  return (
    <div className="dlrow dlset">
      <Btn b={main} cls="btn big"><OsIcon os={main.os} />{t(`${main.label} için indir`, `Download for ${main.label}`)}</Btn>
      {alts.map((a) => <Btn key={a.os} b={a} cls={alt}><OsIcon os={a.os} />{a.label}</Btn>)}
    </div>
  );
}
