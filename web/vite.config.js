import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// base './' : derlenen dist/ klasörü herhangi bir klasörden ya da sunucudan çalışır
export default defineConfig({
  plugins: [react()],
  base: './',
  build: { assetsInlineLimit: 0 },
});
