import Eyebrow from './Eyebrow.jsx';
import PacketScene from './PacketScene.jsx';
import { RACE } from '../data.js';
import { t } from '../i18n.js';

const RACE_END = Math.max(...RACE.map((r) => r.end));

export default function How() {
  return (
    <section className="band" id="nasil">
      <div className="wrap">
        <Eyebrow id="nasil" />
        <div className="shead">
          <h2>{t('Engel iki adımda konur, LocalDNS ikisini de aşar', 'Blocks happen in two steps. LocalDNS gets past both')}</h2>
          <p className="lead">{t('Sağlayıcı önce seni sitenin yanlış adresine yollar, sonra bağlantıda sitenin adını görüp keser.', "Your provider first sends you to the wrong address for the site, then spots the site's name in the connection and cuts it.")}</p>
        </div>
        <PacketScene />
        <div className="how">
          <article className="hcard tile tilt c-lilac">
            <h3>{t('1. Doğru adres', '1. The right address')}</h3>
            <p>{t('Sitenin adresi hem sağlayıcına hem de şifreli bir servise sorulur. Cevaplar farklıysa site engellidir ve doğru adres kullanılır.', "The site's address is asked from both your provider and an encrypted service. If the answers differ, the site is blocked and the right address is used.")}</p>
            <div className="dnsv" aria-label={t('Örnek cevaplar', 'Example answers')}>
              <div className="bad"><span>{t('Sağlayıcının cevabı', "Provider's answer")}</span><b>195.175.254.2</b><small>{t('engel sayfası', 'block page')}</small></div>
              <div className="ok"><span>{t('Şifreli cevap', 'Encrypted answer')}</span><b>162.159.137.232</b><small>{t('gerçek site', 'real site')}</small></div>
            </div>
          </article>
          <article className="hcard tile tilt c-lime">
            <h3>{t('2. Adı gizlenmiş bağlantı', '2. A hidden name')}</h3>
            <p>{t('Bağlantının ilk mesajı sitenin adının ortasından ikiye bölünür ya da araya filtreyi şaşırtan fazladan bir harf girer. Filtre adı tanıyamaz; site mesajın tamamını alır.', "The connection's first message is split in the middle of the site's name, or an extra letter that confuses the filter is slipped in. The filter can't recognize the name; the site still gets the whole message.")}</p>
            <div className="dnsv" aria-label={t('İkiye bölünmüş mesaj', 'Message split in two')}>
              <div className="mid"><span>{t('1. parça', 'Part 1')}</span><b>… disc</b><small>{t('filtre adın yarısını görür', 'the filter sees half the name')}</small></div>
              <div className="ok"><span>{t('2. parça', 'Part 2')}</span><b>ord.com …</b><small>{t('site birleştirir', 'the site joins them')}</small></div>
            </div>
          </article>
          <article className="hcard tile tilt c-peach wide">
            <h3>{t('3. İşe yarayan hatırlanır', '3. What works is remembered')}</h3>
            <p>{t('Birkaç yol sırayla denenir; kesilenin yerine hemen sıradaki geçer. İlk açılan kazanır ve o site için hatırlanır.', 'A few ways are tried one after another; when one is cut, the next takes over at once. The first to open wins and is remembered for that site.')}</p>
            <div className="dnsv sm" aria-label={t('Örnek deneme', 'Example try')}>
              {RACE.map((r) => (
                <div key={r.name} className={r.win ? 'ok' : r.cut ? 'bad' : 'mid'}>
                  <span>{r.name}</span><b>{r.win ? t('kazandı', 'won') : r.res}<em>{r.end - r.start} ms</em></b>
                  {/* zaman çizgisi: denemenin başladığı ve bittiği an (ekrana girince sırayla dolar) */}
                  <i className="rbar" aria-hidden="true"><i style={{ '--s': r.start / RACE_END, '--w': (r.end - r.start) / RACE_END }} /></i>
                </div>
              ))}
            </div>
          </article>
        </div>
      </div>
    </section>
  );
}
