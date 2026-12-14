import Icon from './Icons.jsx';
import { APP, myDownload } from '../data.js';

// Dört sistemin indirme düğmeleri: ziyaretçinin cihazına uygun olan tam genişlikte öne çıkar, diğerleri altında.
// Sayfanın üstünde ve altında aynı bileşen kullanılır; yeni bir sistem eklenince ikisi birden güncellenir.
export default function DownloadButtons({ dark = false }) {
  const d = myDownload();
  const all = [
    { os: 'windows', href: APP.setup, label: 'Windows', icon: 'pc' },
    { os: 'android', href: APP.apk, label: 'Android', icon: 'phone' },
    { os: 'linux', href: d.os === 'linux' ? d.href : APP.linux, label: 'Linux', icon: 'pc' },
    { os: 'mac', href: APP.mac, label: 'macOS', icon: 'pc' },
  ];
  const main = all.find((x) => x.os === d.os) || all[0];
  const alts = all.filter((x) => x !== main);
  const alt = dark ? 'btn big dark' : 'btn big ghost';
  return (
    <div className="dlrow dlset">
      <a className="btn big" href={main.href} download><Icon name="down" />{main.label} için indir</a>
      {alts.map((a) => <a key={a.os} className={alt} href={a.href} download><Icon name={a.icon} />{a.label}</a>)}
    </div>
  );
}
