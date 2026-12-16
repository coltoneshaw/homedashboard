/// <reference types="vitest/config" />
import { fileURLToPath } from 'node:url';
import babel from '@rolldown/plugin-babel';
import react, { reactCompilerPreset } from '@vitejs/plugin-react';
import { defineConfig } from 'vite';
import type { Plugin } from 'vite';

/**
In the dev server, `import { IconPencil } from '@tabler/icons-react'` becomes
`import IconPencil from '@tabler/icons-react/icons/IconPencil'`, so a screen is
sent the few dozen icons the app uses and not all seven thousand. Imported
whole, the package is one 17 MB file before the wall draws anything
(tabler/tabler-icons#1233, back again with Vite 8; its suggested alias to the
static index still sends every icon). A build is not touched: it keeps only
the icons used anyway. Type-only imports are left alone.
*/
function oneFilePerIcon(): Plugin {
  const named = /import\s*\{([^}]*)\}\s*from\s*['"]@tabler\/icons-react['"];?/g;
  return {
    name: 'one-file-per-icon',
    apply: 'serve',
    enforce: 'pre',
    transform(code, id) {
      if (!/\/src\/.*\.tsx?$/.test(id) || !code.includes('@tabler/icons-react')) return null;
      // Each import keeps the lines it had, so stack traces still point at
      // the right line.
      const rewritten = code.replaceAll(named, (whole, names: string) =>
        names
          .split(',')
          .map((name) => name.trim())
          .filter((name) => name !== '')
          .map((name) =>
            name.startsWith('type ')
              ? `import type { ${name.slice(5)} } from '@tabler/icons-react';`
              : `import ${name} from '@tabler/icons-react/icons/${name}';`,
          )
          .join(' ')
          .concat('\n'.repeat(whole.split('\n').length - 1)),
      );
      return rewritten === code ? null : { code: rewritten, map: null };
    },
  };
}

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

export default defineConfig({
  plugins: [
    oneFilePerIcon(),
    react(),
    // The React Compiler auto-memoizes components, so useMemo and useCallback
    // are for semantics (stable identities across effects), not performance.
    // plugin-react v6 dropped its `babel` option; passing it there is silently
    // ignored, which is how a project ends up with the compiler quietly off.
    babel({ presets: [reactCompilerPreset()] }),
  ],
  resolve: {
    alias: {
      // Mirrors "paths" in tsconfig.app.json; vitest reads this config too.
      '@': fileURLToPath(new URL('src', import.meta.url)),
    },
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
    // Every address, not only loopback: `make dev` is reached from another
    // device at this machine's address. The Go server stays on loopback
    // behind the proxy below.
    host: '0.0.0.0',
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
    // CSS modules are really compiled in tests, so a class name a component
    // asks for and the module does not have fails there (see shared/wall/cx.ts)
    // instead of rendering unstyled on the wall.
    css: { include: [/\.module\.css$/] },
  },
});
