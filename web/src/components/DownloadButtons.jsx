import Icon from './Icons.jsx';
import { APP, goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// Dört sistemin indirme düğmeleri: ziyaretçinin cihazına uygun olan tam genişlikte öne çıkar, diğerleri altında.
// Sayfanın üstünde ve altında aynı bileşen kullanılır; yeni bir sistem eklenince ikisi birden güncellenir.
function Btn({ b, cls, children }) {
  if (b.href) return <a className={cls} href={b.href} download>{children}</a>;
  return <a className={cls} href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(b.os); }}>{children}</a>;
}

export default function DownloadButtons({ dark = false }) {
  const d = myDownload();
  const all = [
    { os: 'windows', href: APP.setup, label: 'Windows', icon: 'pc' },
    { os: 'android', href: APP.apk, label: 'Android', icon: 'phone' },
    { os: 'linux', label: 'Linux', icon: 'pc' }, // Linux ve macOS'ta kurulum komutu var: kurulum bölümüne götürür
    { os: 'mac', label: 'macOS', icon: 'pc' },
  ];
  const main = all.find((x) => x.os === d.os) || all[0];
  const alts = all.filter((x) => x !== main);
  const alt = dark ? 'btn big dark' : 'btn big ghost';
  return (
    <div className="dlrow dlset">
      <Btn b={main} cls="btn big"><Icon name="down" />{t(`${main.label} için indir`, `Download for ${main.label}`)}</Btn>
      {alts.map((a) => <Btn key={a.os} b={a} cls={alt}><Icon name={a.icon} />{a.label}</Btn>)}
    </div>
  );
}
