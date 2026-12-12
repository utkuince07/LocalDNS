import DownloadButtons from './DownloadButtons.jsx';

export default function Cta() {
  return (
    <section className="band cta">
      <div className="wrap ctain">
        <div><h2>Bir dakikada hazır.</h2><p>Tek dosya, kurulum yok. Bağlantıyı kesince cihazın eski hâline döner.</p></div>
        <DownloadButtons dark />
      </div>
    </section>
  );
}
