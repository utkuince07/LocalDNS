import { Component } from 'react';
import { t } from '../i18n.js';

// Bir bölüm (ör. canlı demo) çökerse yalnızca o bölüm yerine kısa bir not çıkar; sayfanın geri kalanı çalışmaya devam eder.
export default class ErrorBoundary extends Component {
  constructor(props) {
    super(props);
    this.state = { failed: false };
  }

  static getDerivedStateFromError() {
    return { failed: true };
  }

  componentDidCatch(error) {
    // Geliştirici konsolunda hatanın kendisi görünsün (site hiçbir yere hata raporu göndermez)
    console.error('[LocalDNS] bölüm çizilemedi:', error); // eslint-disable-line no-console
  }

  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <p className="ebound" role="status">
        {this.props.fallback || t('Bu bölüm yüklenemedi. Sayfayı yenilemeyi dene.', "This part couldn't load. Try reloading the page.")}
      </p>
    );
  }
}
