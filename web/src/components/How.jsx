import PacketScene from './PacketScene.jsx';
import { RACE } from '../data.js';
import { t } from '../i18n.js';

export default function How() {
  return (
    <section className="section" id="nasil">
      <div className="container">
        <div className="head center">
          <span className="eyebrow">{t('Nasıl çalışır', 'How it works')}</span>
          <h2>{t('Engel iki yerde. LocalDNS ikisini de aşar.', 'Blocking happens in two places. LocalDNS gets past both.')}</h2>
          <p className="lead">{t("Sağlayıcılar önce DNS'te yanlış adres verir, sonra bağlantının ilk paketindeki site adını (SNI) okuyup keser.", "Providers first return a wrong address in DNS, then read the site name (SNI) in the first packet of the connection and cut it.")}</p>
        </div>
        <PacketScene />
        <div className="steps">
          <article className="step glass">
            <span className="n">01</span>
            <h3>{t('Doğru adres', 'The right address')}</h3>
            <p>{t("Her ad sağlayıcının DNS'ine ve şifreli DNS'e (DoH) birlikte sorulur. Cevaplar farklıysa site engellidir.", "Each name is looked up with both your provider's DNS and encrypted DNS (DoH). If the answers differ, the site is blocked.")}</p>
            <div className="mini" aria-label={t('Örnek DNS cevapları', 'Example DNS answers')}>
              <div className="bad"><span>{t('Sağlayıcı DNS', 'Provider DNS')}</span><b>195.175.254.2</b><small>{t('engel sayfası', 'block page')}</small></div>
              <div className="ok"><span>{t('Şifreli DNS', 'Encrypted DNS')}</span><b>162.159.137.232</b><small>{t('gerçek sunucu', 'real server')}</small></div>
            </div>
          </article>
          <article className="step glass">
            <span className="n">02</span>
            <h3>{t('Okunamayan ilk paket', 'An unreadable first packet')}</h3>
            <p>{t('Bağlantının ilk paketi adın ortasından bölünür ya da araya filtreyi şaşırtan bir bayt girer. Sunucu paketi eksiksiz alır.', 'The first packet is split in the middle of the name, or an extra byte that confuses the filter is slipped in. The server still gets the whole packet.')}</p>
            <div className="mini" aria-label={t('Bölünmüş ilk paket', 'Split first packet')}>
              <div className="mid"><span>{t('1. parça', 'Part 1')}</span><b>16 03 01 … disc</b><small>{t('filtre yarım ad görür', 'filter sees half a name')}</small></div>
              <div className="ok"><span>{t('2. parça', 'Part 2')}</span><b>ord.com …</b><small>{t('sunucu birleştirir', 'server joins them')}</small></div>
            </div>
          </article>
          <article className="step glass">
            <span className="n">03</span>
            <h3>{t('En hızlı yöntem kazanır', 'The fastest method wins')}</h3>
            <p>{t('Yöntemler kademeli yarışla denenir: kesilen yöntemin yerine hemen sıradaki geçer, ilk cevap alan kazanır ve o site için hatırlanır.', 'Methods race in staggered order: when one is cut, the next takes over at once; the first to get an answer wins and is remembered for that site.')}</p>
            <div className="mini race" aria-label={t('Örnek yarış', 'Example race')}>
              {RACE.map((r) => (
                <div key={r.name} className={r.win ? 'ok' : r.cut ? 'bad' : 'mid'}>
                  <span>{r.name}</span><b>{r.win ? t('kazandı', 'won') : r.res}<em>{r.end - r.start} ms</em></b>
                </div>
              ))}
            </div>
          </article>
        </div>
      </div>
    </section>
  );
}
