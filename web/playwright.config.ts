import { defineConfig } from '@playwright/test';

/**
End-to-end tests against a RUNNING app (`make dev` or `make docker-run`).

Unit tests render components in jsdom; these load the real bundle in a real
browser, which is the only place a lazy chunk that fails to load, a wrong
vite base, or a broken proxy shows up.

  E2E_BASE_URL=http://127.0.0.1:8080 make ui-e2e
*/
export default defineConfig({
  testDir: './e2e',
  timeout: 30_000,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: process.env['E2E_BASE_URL'] ?? 'http://127.0.0.1:8080',
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
});
