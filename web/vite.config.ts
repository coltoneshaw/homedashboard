/// <reference types="vitest/config" />
import { fileURLToPath } from 'node:url';
import babel from '@rolldown/plugin-babel';
import react, { reactCompilerPreset } from '@vitejs/plugin-react';
import { defineConfig, type Plugin } from 'vite';
import { WHOLE_MARK } from './src/lib/wholeMark';

// The dev server proxies the API to the Go server. One entry, because the API
// is namespaced: without a prefix the dev server cannot tell an API GET from a
// client route, and a missing entry answers index.html, so the fetch succeeds
// and the JSON parse fails far from the cause.
//
// The target is VITE_PROXY_TARGET when set, else the Go server's own
// LISTEN_ADDR, so `LISTEN_ADDR=127.0.0.1:8091 VITE_PORT=5181 make dev` points
// one builder's frontend at that builder's backend with nothing else to set.
const listenAddress = process.env['LISTEN_ADDR'];
const apiTarget =
  process.env['VITE_PROXY_TARGET'] ??
  (listenAddress === undefined ? 'http://127.0.0.1:8090' : `http://${listenAddress}`);

// Each builder has a port of its own (VITE_PORT). strictPort, because Vite's
// habit of quietly taking the next free port would put one builder's browser
// on another builder's server.
const port = Number(process.env['VITE_PORT'] ?? 5173);

// Ends each entry script with a statement that marks the page whole, as its
// last bytes: after minifying and after any module order, so nothing runs
// after it. A script that loads without the mark did not run to its end, and
// public/loadAgain.js loads the page again at once instead of waiting for the
// drawn mark. Builds only: the dev server's script has no mark and is never
// judged by it. Chunks loaded later are not entries and carry no mark.
function markWhole(): Plugin {
  return {
    name: 'mark-whole',
    apply: 'build',
    generateBundle(_options, bundle) {
      for (const file of Object.values(bundle)) {
        if (file.type === 'chunk' && file.isEntry) file.code += WHOLE_MARK;
      }
    },
  };
}

export default defineConfig({
  plugins: [
    react(),
    // The React Compiler auto-memoizes components, so useMemo and useCallback
    // are for semantics (stable identities across effects), not performance.
    // plugin-react v6 dropped its `babel` option; passing it there is silently
    // ignored, which is how a project ends up with the compiler quietly off.
    babel({ presets: [reactCompilerPreset()] }),
    markWhole(),
  ],
  resolve: {
    // Mirrors "paths" in tsconfig.app.json; vitest reads this config too.
    alias: { '@': fileURLToPath(new URL('src', import.meta.url)) },
  },
  // Absolute, never './': a relative base resolves assets against the current
  // path, so a deep link to /goals/3 asks for /goals/assets/... and gets the
  // shell back as text/html. `make webui-check` enforces this.
  base: '/',
  build: {
    outDir: '../internal/httpapi/webui',
    emptyOutDir: true,
  },
  server: {
    port,
    strictPort: true,
    proxy: {
      // changeOrigin stays false: the server refuses a write whose Origin does
      // not match Host, and rewriting Host to the Go address would make every
      // POST from the dev server look foreign.
      '/api/v1': { target: apiTarget, changeOrigin: false },
    },
  },
  test: {
    // Only unit tests; e2e/*.spec.ts are Playwright's.
    include: ['src/**/*.test.{ts,tsx}'],
    environment: 'jsdom',
    setupFiles: ['src/test/setup.ts'],
    globals: false,
    // Threads start faster than forks and share the module graph's cost: about
    // a third off the suite, green five runs in a row (#256).
    pool: 'threads',
    // A shared box under load (load 25 to 30 is normal here) can take longer
    // than 5s to run a correct test. This is headroom for that, not room for
    // slow tests: a test that is slow on a quiet box is still a bug.
    testTimeout: 15_000,
    // CSS modules are really compiled in tests, so a class name a component
    // asks for and the module does not have fails there (see shared/wall/cx.ts)
    // instead of rendering unstyled on the wall.
    css: { include: [/\.module\.css$/] },
  },
});
