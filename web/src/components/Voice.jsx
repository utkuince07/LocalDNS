import { useState } from 'react';
import Icon from './Icons.jsx';
import { METHODS } from '../data.js';

export default function Voice() {
  const [sel, setSel] = useState(1);
  const [copied, setCopied] = useState(false);
  const m = METHODS[sel - 1];
  const cmd = `winws.exe ${m.args.join(' ')}`;

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(cmd);
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      setCopied(false);
    }
  };

  return (
    <section className="band alt" id="ses">
      <div className="wrap voice">
        <div>
          <h2>"RTC Bağlanıyor"da takılmaya son</h2>
          <p className="lead mt">LocalDNS ses sunucularını güvenli DNS ile bulur ve sesi doğrudan gönderir; çoğu bağlantıda bu yeterlidir. Ses yine de bağlanmıyorsa sağlayıcın uygulamanın ses paketlerini engelliyordur: Ayarlar'dan ses aşmasını aç. LocalDNS resmi zapret sürümünü kendisi indirir ve yalnızca Discord ses portlarında (UDP 50000–65535) çalıştırır.</p>
          <p className="note">İpucu: Discord'da Ayarlar &gt; Ses ve Görüntü &gt; "Hizmet Kalitesi Yüksek Paket Önceliği" seçeneğini kapat.</p>
        </div>
        <div>
          <h3>Sağlayıcına uyan yöntemi seç</h3>
          <div className="seg" role="radiogroup" aria-label="Ses aşma yöntemi">
            {METHODS.map((x) => (
              <button key={x.n} role="radio" aria-checked={sel === x.n} className={sel === x.n ? 'on' : ''} onClick={() => setSel(x.n)}>
                {x.n} · {x.name}
              </button>
            ))}
          </div>
          <div className="mcard">
            <b>{m.n}</b>
            <div><strong>{m.name}</strong><p>{m.text}</p></div>
          </div>
          <div className="code">
            <div className="chead"><span>Uygulamanın çalıştırdığı komut</span>
              <button onClick={copy} aria-live="polite"><Icon name={copied ? 'check' : 'copy'} size={16} />{copied ? 'Kopyalandı' : 'Kopyala'}</button>
            </div>
            <pre><code>{cmd}</code></pre>
          </div>
          <p className="cap">Yöntem değişince ses aşması anında yeniden başlar; Discord'da ses kanalından çıkıp tekrar girmen yeter.</p>
        </div>
      </div>
    </section>
  );
}
