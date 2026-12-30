# LocalDNS web sitesi

React + Vite ile yazılmış tanıtım sitesi. Ana açıklama için depo kökündeki README'ye bakın.

```bash
npm ci
npm run dev      # geliştirme sunucusu
npm run build    # dist/ (Vercel main'e her gönderimde kendisi derleyip yayınlar)
```

`VITE_REPO=kullanici/depo` verilirse indirme düğmeleri o deponun son GitHub sürümüne (Releases) bağlanır.

**Tarz:** mavi-beyaz, düz yüzeyler. Güncel görünüm `src/styles/fresh.css` içinde ve en son yüklenir; hareketler `motion.css` ile `guide.css`'te.
