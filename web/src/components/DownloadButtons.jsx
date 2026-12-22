import OsIcon from './OsIcon.jsx';
import { APP, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// Dört sistemin indirme düğmeleri: ziyaretçinin cihazına uygun olan tam genişlikte öne çıkar, diğerleri altında.
// Sayfanın üstünde ve altında aynı bileşen kullanılır; yeni bir sistem eklenince ikisi birden güncellenir.
// Windows ve Android: dosya inmeye başlar ve sayfa o sistemin kurulum adımlarına iner
function Btn({ b, cls, children }) {
  if (b.href) return <a className={cls} href={b.href} download onClick={() => goInstall(b.os)}>{children}</a>;
  return <a className={cls} href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(b.os); }}>{children}</a>;
}

export default function DownloadButtons({ dark = false }) {
  const d = myDownload();
  const all = [
    { os: 'windows', href: APP.setup, label: 'Windows' },
    { os: 'android', href: APP.apk, label: 'Android' },
    { os: 'linux', label: 'Linux' }, // Linux ve macOS'ta kurulum komutu var: kurulum bölümüne götürür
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
