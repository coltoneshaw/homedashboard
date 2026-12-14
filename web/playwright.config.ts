import { defineConfig } from '@playwright/test';

/**
End-to-end tests against the real binary: the Go server with the bundle
embedded, on a scratch database that `make ui-e2e` creates and drops.

Unit tests render components in jsdom with the API stubbed; these load the
real bundle in a real browser and talk to the real server, which is the only
place a lazy chunk that fails to load, a wrong vite base, a cookie the browser
will not keep, or a page the CSP refuses shows up.

Run it with `make ui-e2e`, which builds the binary, makes the database and
sets E2E_BIN, E2E_DATABASE_URL and E2E_ADDR. Playwright starts the server itself and stops
it afterwards.
*/
const binary = process.env['E2E_BIN'] ?? '';
const address = process.env['E2E_ADDR'] ?? '127.0.0.1:8190';
const baseURL = `http://${address}`;

// Without the variables there is nothing to start. Say what to run instead,
// here and not at import: knip and the linter load this file too.
const HOW_TO_RUN = 'echo "E2E_BIN is not set: run the browser tests with make ui-e2e" >&2; exit 1';

/**
What the server under test is started with. The spec runs the binary's host
commands (`parent add`, `device add`) with the same environment, so they reach
the same database and print links to the same address.
*/
export const serverEnvironment: Record<string, string> = {
  DATABASE_URL: process.env['E2E_DATABASE_URL'] ?? '',
  LISTEN_ADDR: address,
  PUBLIC_URL: baseURL,
  // The database is empty: the server brings the schema up itself.
  MIGRATE_ON_START: 'true',
  LOG_FORMAT: 'text',
};

export default defineConfig({
  testDir: './e2e',
  timeout: 30_000,
  retries: 0,
  // One server and one database: the specs run in order, in one worker.
  workers: 1,
  fullyParallel: false,
  reporter: [['list']],
  use: {
    baseURL,
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
  webServer: {
    command: binary === '' ? HOW_TO_RUN : binary,
    env: serverEnvironment,
    url: `${baseURL}/healthz`,
    // Never a server that was already there: it would be on another database.
    reuseExistingServer: false,
    timeout: 30_000,
    // The server logs a line per request to stderr, which buries the results.
    // E2E_VERBOSE=1 shows it, for when the server will not start.
    stdout: 'ignore',
    stderr: binary !== '' && process.env['E2E_VERBOSE'] === undefined ? 'ignore' : 'pipe',
  },
});
