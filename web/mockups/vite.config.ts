import { fileURLToPath } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// The mockups' own dev server: the real tile parts and design system, with a
// stubbed server. Run from web/: yarn vite --config mockups/vite.config.ts
export default defineConfig({
  root: fileURLToPath(new URL('money-redraw', import.meta.url)),
  plugins: [react()],
  resolve: { alias: { '@': fileURLToPath(new URL('../src', import.meta.url)) } },
  server: { port: Number(process.env['MOCKUP_PORT'] ?? 5599), strictPort: true, fs: { allow: ['..'] } },
});
