import Icon from './Icons.jsx';
import { t } from '../i18n.js';

// VPN ile dürüst karşılaştırma: LocalDNS'in yapmadıkları da yazılır
const ROWS = [
  [t('Trafik nereden geçer', 'Where traffic goes'), t('Doğrudan siteye', 'Straight to the site'), t('Uzaktaki bir sunucudan', 'Through a remote server'), 1],
  [t('Hız ve gecikme', 'Speed and latency'), t('Arada sunucu yok', 'No server in between'), t('Sunucunun uzaklığına bağlı', 'Depends on the server distance'), 1],
  [t('Discord sesi ve oyunlar', 'Discord voice and games'), t('Doğrudan bağlanır, dokunulmaz', 'Connect directly, untouched'), t('Sunucu üzerinden gider', 'Go through the server'), 1],
  [t('Hesap', 'Account'), t('Yok', 'None'), t('Çoğunlukla gerekir', 'Usually required'), 1],
  [t('Ücret', 'Price'), t('Ücretsiz, açık kaynak', 'Free, open source'), t('Çoğu ücretli', 'Mostly paid'), 1],
  [t('IP adresini gizler', 'Hides your IP address'), t('Hayır', 'No'), t('Evet', 'Yes'), 0],
  [t('IP adresinden engellenen siteler', 'Sites blocked by IP address'), t('Açamaz', "Can't open"), t('Açar', 'Opens them'), 0],
];

const POINTS = [
  t('Trafiğin senin cihazından çıkmaz, başka birinin sunucusuna uğramaz', 'Your traffic never passes through anyone else\'s server'),
  t('Ses ve oyun paketlerine dokunulmaz; sürücü kurulmaz', 'Voice and game packets are untouched; no driver is installed'),
  t('Kesince DNS ve proxy ayarları eski haline döner', 'Disconnect and DNS and proxy settings go back as they were'),
  t('Kaynak kodu açık; dosyalar GitHub Actions ile derlenir', 'Open source code; files are built by GitHub Actions'),
];

export default function Why() {
  return (
    <section className="sec" id="neden">
      <div className="container why">
        <div className="sh l rv">
          <span className="eyb"><b>03</b>{t('Neden LocalDNS', 'Why LocalDNS')}</span>
          <h2>{t('LocalDNS mi, VPN mi?', 'LocalDNS or a VPN?')}<br /><span className="gt">{t('Farkı şu.', "Here's the difference.")}</span></h2>
          <p className="lead">{t("VPN trafiğini uzaktaki bir sunucuya gönderir. LocalDNS ise yalnızca engeli aşacak kadar değişiklik yapar; bağlantı doğrudan siteye gider.", 'A VPN sends your traffic to a remote server. LocalDNS changes only what it takes to get past the block; the connection goes straight to the site.')}</p>
          <ul className="chk rvs">{POINTS.map((p) => <li key={p}><Icon name="check" size={17} />{p}</li>)}</ul>
        </div>
        <div>
          <div className="card cmp rvs">
            <table>
              <caption className="sr">{t('LocalDNS ile VPN karşılaştırması', 'LocalDNS compared with a VPN')}</caption>
              <thead><tr><th scope="col"><span className="sr">{t('Özellik', 'Feature')}</span></th><th scope="col" className="me">LocalDNS</th><th scope="col">VPN</th></tr></thead>
              <tbody>
                {ROWS.map(([k, a, b, good]) => (
                  <tr key={k}>
                    <th scope="row">{k}</th>
                    <td className={`me ${good ? 'y' : 'n'}`}><Icon name={good ? 'check' : 'close'} size={15} />{a}</td>
                    <td>{b}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="cmp-note"><Icon name="info" size={16} />{t('LocalDNS bir gizlilik ya da anonimlik aracı değildir: IP adresini gizlemez. Yalnızca sağlayıcının DNS ve site adı (SNI) engellerini aşar.', "LocalDNS isn't a privacy or anonymity tool: it doesn't hide your IP address. It only gets past your provider's DNS and site-name (SNI) blocks.")}</p>
        </div>
      </div>
    </section>
  );
}
