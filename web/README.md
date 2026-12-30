# LocalDNS web sitesi

React + Vite ile yazılmış tanıtım sitesi. Ana açıklama için depo kökündeki README'ye bakın.

```bash
npm ci
npm run dev      # geliştirme sunucusu
npm run build    # dist/ (Vercel main'e her gönderimde kendisi derleyip yayınlar)
```

`VITE_REPO=kullanici/depo` verilirse indirme düğmeleri o deponun son GitHub sürümüne (Releases) bağlanır.

**Tarz:** Riva Uninstaller ile Riva Desk'in karışımı. Renkler ve yazı tipi `src/styles/tokens.css` içinde; her alan kendi renk takımını taşır
(`.f-teal`, `.f-mint`, `.f-grey`, `.f-night`). Hareketler `src/styles/motion.css` içinde: yalnızca `opacity` / `transform` / `translate` / `scale`.
