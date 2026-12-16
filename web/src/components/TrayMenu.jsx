import { t } from '../i18n.js';

// Windows sistem tepsisi menüsü: demo ile aynı durumu gösterir ve yönetir
export default function TrayMenu({ demo }) {
  const { state } = demo;
  const on = state === 'açık';
  const busy = state === 'başlıyor' || state === 'duruyor';
  const tip = on ? t('LocalDNS – Bağlı', 'LocalDNS – Connected') : busy ? t('LocalDNS – Bekleyin…', 'LocalDNS – Please wait…') : t('LocalDNS – Kapalı', 'LocalDNS – Off');
  return (
    <div className="tray">
      <div className="tt" aria-live="polite">{tip}</div>
      <div className="menu" role="menu" aria-label={t('Tepsi menüsü', 'Tray menu')}>
        <button role="menuitem" className="d" onClick={() => demo.setTab('home')}>{t("LocalDNS'i aç", 'Open LocalDNS')}</button>
        <button role="menuitem" disabled={busy} onClick={demo.toggle}>{on ? t('Bağlantıyı kes', 'Disconnect') : t('Bağlan', 'Connect')}</button>
        <hr />
        <button role="menuitem" disabled={!on} onClick={demo.disconnect} title={t('Demo: bağlantıyı keser', 'Demo: disconnects')}>{t('Çıkış', 'Exit')}</button>
      </div>
      <div className="bar" aria-hidden="true">{t('TR', 'EN')}&nbsp;&nbsp;^ <i className={on ? 'on' : ''} /> 21:40</div>
    </div>
  );
}
