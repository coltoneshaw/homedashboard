import { fileURLToPath } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// The claim mockup's own dev server: the real design system and Admin, with a
// stubbed server. Run from web/: corepack yarn vite --config mockups/claim/vite.config.ts
export default defineConfig({
  root: fileURLToPath(new URL('.', import.meta.url)),
  plugins: [react()],
  resolve: { alias: { '@': fileURLToPath(new URL('../../src', import.meta.url)) } },
  server: { port: Number(process.env['MOCKUP_PORT'] ?? 5598), strictPort: true, fs: { allow: ['../..'] } },
});
