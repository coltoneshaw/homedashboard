/// <reference types="vitest/config" />
import { fileURLToPath } from 'node:url';
import babel from '@rolldown/plugin-babel';
import react, { reactCompilerPreset } from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// The dev server proxies the API to the Go server. One entry, because the API
// is namespaced: without a prefix the dev server cannot tell an API GET from a
// client route, and a missing entry answers index.html, so the fetch succeeds
// and the JSON parse fails far from the cause. ws:true covers websocket
// upgrades under the same prefix.
const apiTarget = process.env['VITE_PROXY_TARGET'] ?? 'http://127.0.0.1:8080';

export default defineConfig({
  plugins: [
    react(),
    // The React Compiler auto-memoizes components, so useMemo and useCallback
    // are for semantics (stable identities across effects), not performance.
    // plugin-react v6 dropped its `babel` option; passing it there is silently
    // ignored, which is how a project ends up with the compiler quietly off.
    babel({ presets: [reactCompilerPreset()] }),
  ],
  resolve: {
    // Mirrors "paths" in tsconfig.app.json; vitest reads this config too.
    alias: { '@': fileURLToPath(new URL('src', import.meta.url)) },
  },
  // Absolute, never './': a relative base resolves assets against the current
  // path, so a deep link to /notes/3 asks for /notes/assets/... and gets the
  // shell back as text/html. `make webui-check` enforces this.
  base: '/',
  build: {
    outDir: '../internal/httpapi/webui',
    emptyOutDir: true,
  },
  server: {
    proxy: {
      '/api/v1': { target: apiTarget, changeOrigin: true, ws: true },
    },
  },
  test: {
    // Only unit tests; e2e/*.spec.ts are Playwright's.
    include: ['src/**/*.test.{ts,tsx}'],
    environment: 'jsdom',
    setupFiles: ['src/test/setup.ts'],
    globals: false,
  },
});
