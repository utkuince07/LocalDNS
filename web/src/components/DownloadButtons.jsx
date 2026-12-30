import OsIcon from './OsIcon.jsx';
import { goInstall, myDownload } from '../data.js';
import { t } from '../i18n.js';

// Girişteki iki indirme düğmesi: ziyaretçinin cihazı ve bir başka sistem (dördü birden alttaki şeritte durur).
// Düğmeler dosyayı indirmez: sayfa o sistemin kurulum bölümüne iner, dosya oradaki düğmeyle indirilir
function Btn({ b, cls, children }) {
  return <a className={cls} href="#kurulum" onClick={(e) => { e.preventDefault(); goInstall(b.os); }}>{children}</a>;
}

export default function DownloadButtons() {
  const d = myDownload();
  const all = [
    { os: 'windows', label: 'Windows' },
    { os: 'android', label: 'Android' },
    { os: 'linux', label: 'Linux' },
    { os: 'mac', label: 'macOS' },
  ];
  const main = all.find((x) => x.os === d.os) || all[0];
  const second = all.find((x) => x !== main && x.os !== 'mac');
  return (
    <div className="dlrow dlset">
      <Btn b={main} cls="btn big"><OsIcon os={main.os} />{t(`${main.label} için indir`, `Download for ${main.label}`)}</Btn>
      <Btn b={second} cls="btn big ghost"><OsIcon os={second.os} />{t(`${second.label} için indir`, `Download for ${second.label}`)}</Btn>
    </div>
  );
}
