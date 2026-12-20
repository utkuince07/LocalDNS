import Icon from './Icons.jsx';
import { t } from '../i18n.js';

// Kısa güven şeridi: yalnızca uygulamanın gerçekten yaptıkları
const FACTS = [
  { icon: 'server', k: t('Sunucu yok', 'No servers'), v: t('Trafik başka birinin sunucusundan geçmez; her şey cihazında.', "Traffic never goes through anyone's server; it all runs on your device.") },
  { icon: 'user', k: t('Hesap yok', 'No account'), v: t('Kayıt, e-posta ya da telefon numarası istenmez.', 'No sign-up, email or phone number.') },
  { icon: 'block', k: t('Telemetri yok', 'No telemetry'), v: t('Kullanım istatistiği ve ziyaret ettiğin siteler gönderilmez.', "No usage statistics; the sites you visit are never sent.") },
  { icon: 'code', k: t('Açık kaynak', 'Open source'), v: t('MIT lisanslı; dosyalar açık koddan GitHub Actions ile derlenir.', 'MIT licensed; files are built from the open code by GitHub Actions.') },
];

export default function Proof() {
  return (
    <section className="proof" aria-label={t('Neden güvenilir', 'Why you can trust it')}>
      <div className="container">
        <div className="proof-grid">
          {FACTS.map((f) => (
            <div className="fact glass" key={f.k}>
              <span className="fi"><Icon name={f.icon} size={20} /></span>
              <div><b>{f.k}</b><span>{f.v}</span></div>
            </div>
          ))}
        </div>
        <div className="platforms">
          <em>{t('Çalıştığı yerler', 'Runs on')}</em>
          <span><Icon name="pc" size={18} />Windows 10 / 11</span>
          <span><Icon name="phone" size={18} />Android 7+</span>
          <span><Icon name="tv" size={18} />Android TV</span>
          <span><Icon name="pc" size={18} />Linux</span>
          <span><Icon name="pc" size={18} />macOS 11+</span>
        </div>
      </div>
    </section>
  );
}
