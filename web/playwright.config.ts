import { defineConfig, devices } from '@playwright/test';

/**
Browser tests: the real binary, the real bundle and a real database, driven
through a real browser. `make ui-e2e` builds the binary, makes an empty
scratch database, and runs this; this file starts the server on it (which
migrates as it starts), `e2e/seed.ts` fills it with the sample family, and
the database is dropped afterwards. Nothing here touches the dev database.

They are not part of `make check`. `docs/testing.md` says what belongs here
and what belongs in a component test.

To run against a server that is already up instead, set E2E_BASE_URL.
*/
const address = process.env['E2E_ADDR'] ?? '127.0.0.1:8180';
const baseURL = process.env['E2E_BASE_URL'] ?? `http://${address}`;
const binary = process.env['E2E_BIN'];

export default defineConfig({
  testDir: './e2e',
  timeout: 30_000,
  retries: 0,
  // One server and one database: the tests share them, so they take turns.
  workers: 1,
  reporter: [['list']],
  // Every spec runs at all three sizes, so it is written once. The names are
  // what `e2e/sizes.ts` and the screenshots use. The wall is the 4K panel at
  // 1.5x scaling (2560 x 1440 layout); the phone is touch with a mobile UA.
  projects: [
    {
      name: 'wall',
      use: { ...devices['Desktop Chrome'], viewport: { width: 2560, height: 1440 } },
    },
    {
      name: 'laptop',
      use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } },
    },
    {
      name: 'phone',
      use: {
        ...devices['Pixel 7'],
        viewport: { width: 390, height: 844 },
        hasTouch: true,
        isMobile: true,
      },
    },
  ],
  globalSetup: './e2e/seed.ts',
  use: {
    baseURL,
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
  ...(binary &&
    !process.env['E2E_BASE_URL'] && {
      webServer: {
        command: `${binary} serve`,
        url: `${baseURL}/api/v1/health`,
        reuseExistingServer: false,
        stdout: process.env['E2E_VERBOSE'] ? ('pipe' as const) : ('ignore' as const),
        stderr: process.env['E2E_VERBOSE'] ? ('pipe' as const) : ('ignore' as const),
        env: {
          DATABASE_URL: process.env['E2E_DATABASE_URL'] ?? '',
          LISTEN_ADDR: address,
          PUBLIC_URL: baseURL,
          MIGRATE_ON_START: 'true',
        },
      },
    }),
});
