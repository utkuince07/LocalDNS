import DownloadButtons from './DownloadButtons.jsx';

export default function Cta() {
  return (
    <section className="band cta">
      <div className="wrap ctain">
        <div><h2>İndir, bas, bağlan.</h2><p>Hesap yok, sunucu yok. Bağlantıyı kesince cihazın eski hâline döner.</p></div>
        <DownloadButtons dark />
      </div>
    </section>
  );
}
