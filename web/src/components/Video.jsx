import { useRef, useState } from 'react';
import { lang, t } from '../i18n.js';

// Tanıtım videosu (scripts/video ile kaydedilir). Sayfa açılırken hiç indirilmez: yalnızca kapak görseli görünür,
// oynat'a basınca video yüklenir. Sesli anlatımlıdır; kendiliğinden oynamaz (telefonda veri ve pil harcamasın).
const LEN = lang === 'en' ? '1:20' : '1:24';
const SRC = `${import.meta.env.BASE_URL}video/tanitim-${lang === 'en' ? 'en' : 'tr'}`;

export default function Video() {
  const ref = useRef(null);
  const [on, setOn] = useState(false);
  const play = () => {
    setOn(true);
    const v = ref.current;
    if (v) v.play().catch(() => {});
  };
  return (
    <section className="band f-grey" id="video">
      <div className="wrap">
        <div className="shead">
          <h2>{t('Bir dakikada LocalDNS', 'LocalDNS in a minute')}</h2>
          <p className="lead">{t('İndirmeden bağlanmaya, ayarlardan telefona: uygulamanın kendisi, adım adım.', 'From download to connecting, from settings to your phone: the real app, step by step.')}</p>
        </div>
        <div className={`vbox${on ? ' on' : ''}`}>
          <video
            ref={ref}
            controls={on}
            playsInline
            preload="none"
            poster={`${SRC}.webp`}
            width="1920"
            height="1080"
            aria-label={t('LocalDNS tanıtım videosu', 'LocalDNS promo video')}
          >
            <source src={`${SRC}.webm`} type="video/webm" />
            <source src={`${SRC}.mp4`} type="video/mp4" />
            <track kind="captions" src={`${SRC}.vtt`} srcLang={lang} label={t('Türkçe', 'English')} />
          </video>
          {!on && (
            <button type="button" className="vplay" onClick={play}>
              <span className="vbtn" aria-hidden="true"><svg viewBox="0 0 24 24" width="28" height="28"><path d="M8 5.5v13a1 1 0 0 0 1.5.86l11-6.5a1 1 0 0 0 0-1.72l-11-6.5A1 1 0 0 0 8 5.5z" fill="currentColor" /></svg></span>
              <span className="vlbl">{t('Videoyu izle', 'Watch the video')} <small>{LEN} · {t('sesli', 'with voice')}</small></span>
            </button>
          )}
        </div>
      </div>
    </section>
  );
}
