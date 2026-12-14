import Icon from './Icons.jsx';
import { APP, ANDROID_INSTALL, BREW_CMD, INSTALL, INSTALL_CMD, LINUX_INSTALL, MAC_INSTALL, REQS } from '../data.js';

export default function Install() {
  return (
    <section className="band alt" id="kurulum">
      <div className="wrap">
        <h2>Bir dakikada hazır</h2>
        <ol className="inst">
          {INSTALL.map((s, i) => (
            <li key={s.title}><span className="num">{i + 1}</span><h3>{s.title}</h3><p>{s.text}</p></li>
          ))}
        </ol>
        <div className="dlrow">
          <a className="btn sm" href={APP.file} download><Icon name="down" size={18} />Windows x64</a>
          <a className="btn sm ghost" href={APP.fileArm} download title="Snapdragon işlemcili Windows dizüstüleri"><Icon name="down" size={18} />Windows ARM64</a>
        </div>
        <div className="andr">
          <h3><Icon name="phone" size={20} />Android</h3>
          <ol>
            {ANDROID_INSTALL.map((s) => <li key={s.title}><b>{s.title}:</b> {s.text}</li>)}
          </ol>
          <a className="btn sm" href={APP.apk} download><Icon name="down" size={18} />LocalDNS.apk</a>
        </div>
        <div className="andr">
          <h3><Icon name="pc" size={20} />Linux</h3>
          <ol>
            {LINUX_INSTALL.map((s) => <li key={s.title}><b>{s.title}:</b> {s.text}</li>)}
          </ol>
          <div className="code"><pre>{INSTALL_CMD}</pre></div>
          <div className="dlrow">
            <a className="btn sm" href={APP.linux} download><Icon name="down" size={18} />amd64</a>
            <a className="btn sm ghost" href={APP.linuxArm} download><Icon name="down" size={18} />arm64</a>
          </div>
        </div>
        <div className="andr">
          <h3><Icon name="pc" size={20} />macOS</h3>
          <ol>
            {MAC_INSTALL.map((s) => <li key={s.title}><b>{s.title}:</b> {s.text}</li>)}
          </ol>
          <div className="code"><pre>{INSTALL_CMD}</pre></div>
          <div className="code"><pre>{BREW_CMD}</pre></div>
          <div className="dlrow">
            <a className="btn sm" href={APP.mac} download><Icon name="down" size={18} />Apple Silicon</a>
            <a className="btn sm ghost" href={APP.macIntel} download><Icon name="down" size={18} />Intel</a>
          </div>
        </div>
        <div className="req">
          {REQS.map((r) => <span key={r}><Icon name="check" size={18} />{r}</span>)}
        </div>
      </div>
    </section>
  );
}
