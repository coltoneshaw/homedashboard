/// <reference types="vitest/config" />
import { readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { brotliCompressSync, constants, gzipSync } from 'node:zlib';
import babel from '@rolldown/plugin-babel';
import react, { reactCompilerPreset } from '@vitejs/plugin-react';
import postcss from 'postcss';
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

// The text files of a build, written again beside themselves as .br and .gz
// (node's own zlib, so no new tool), which the Go server sends to a browser
// that asks for them (internal/httpapi/webui.go). index.html is left out: the
// server stamps it with the version on every answer. A variant that is not
// smaller is not written.
const compressible = /\.(js|css|svg|json|map|webmanifest|txt)$/;
function precompress(): Plugin {
  let outDirectory = '';
  return {
    name: 'precompress',
    apply: 'build',
    configResolved(config) {
      outDirectory = path.join(config.root, config.build.outDir);
    },
    closeBundle() {
      const walk = (directory: string): void => {
        for (const entry of readdirSync(directory)) {
          const file = path.join(directory, entry);
          if (statSync(file).isDirectory()) walk(file);
          else if (compressible.test(entry)) {
            const data = readFileSync(file);
            const variants: [string, Buffer][] = [
              [
                '.br',
                brotliCompressSync(data, { params: { [constants.BROTLI_PARAM_QUALITY]: 11 } }),
              ],
              ['.gz', gzipSync(data, { level: 9 })],
            ];
            for (const [extension, packed] of variants) {
              if (packed.length < data.length) writeFileSync(file + extension, packed);
            }
          }
        }
      };
      walk(outDirectory);
    },
  };
}

// @mantine/schedule ships one styles.css for every view, and every change in
// the page restyles against all of it. The app draws only these parts (and
// what each draws inside it): the rules for any other part's classes are left
// out, in the dev server as in a build. A part's classes are in its own
// .module.css.mjs under esm/components/<part>. src/app/scheduleStyles.test.ts
// fails when a part is imported from @mantine/schedule without its name here.
const scheduleParts = [
  'AgendaView',
  'CurrentTimeIndicator',
  'DayView',
  'MonthView',
  'MoreEvents',
  'ScheduleEvent',
  'ScheduleHeader',
];
const scheduleStyles = /@mantine\/schedule\/styles\.css(?:\?.*)?$/;
const mantineClass = /\.(m_[\da-f]+)/g;
function classesIn(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const file = path.join(directory, entry.name);
    if (entry.isDirectory()) return classesIn(file);
    if (!entry.name.endsWith('.module.css.mjs')) return [];
    return readFileSync(file, 'utf8').match(/m_[\da-f]+/g) ?? [];
  });
}
function scheduleStylesInUse(): Plugin {
  return {
    name: 'schedule-styles-in-use',
    transform(code, id) {
      if (!scheduleStyles.test(id)) return;
      const components = path.join(path.dirname(id.replace(/\?.*$/, '')), 'esm/components');
      const kept = new Set(scheduleParts.flatMap((part) => classesIn(path.join(components, part))));
      const isKept = (selector: string) => {
        for (const [, name] of selector.matchAll(mantineClass)) {
          if (name === undefined || !kept.has(name)) return false;
        }
        return true;
      };
      const root = postcss.parse(code);
      root.walkRules((rule) => {
        const selectors = rule.selectors.filter((selector) => isKept(selector));
        if (selectors.length === 0) rule.remove();
        else rule.selectors = selectors;
      });
      root.walkAtRules((atRule) => {
        if (atRule.nodes?.length === 0) atRule.remove();
      });
      return { code: root.toString(), map: null };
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
    scheduleStylesInUse(),
    markWhole(),
    precompress(),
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
