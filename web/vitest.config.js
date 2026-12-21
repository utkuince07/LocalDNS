import { defineConfig } from 'vitest/config';

// Birim testleri: arama, indirme seçimi ve sürüm notları gibi saf mantık. Ağ yok, tarayıcı yok
// (vite.config.js derleme sırasında GitHub'a sorar; testler ona bağlı değildir).
export default defineConfig({
  define: {
    'import.meta.env.VITE_REPO': JSON.stringify('utkuince07/LocalDNS'),
    'import.meta.env.VITE_VERSION': JSON.stringify('v2.0.42'),
    'import.meta.env.VITE_DATE': JSON.stringify(''),
    'import.meta.env.VITE_RELEASES': JSON.stringify([]),
  },
  test: { environment: 'node', include: ['test/**/*.test.js'] },
});
