import { spawn, type ChildProcess } from 'node:child_process';
import http from 'node:http';
import { expect, test } from '@playwright/test';
import { MORNING, mainAddress } from './clock';
import { pins } from './family';

// An open screen picks up a new version after the server restarts behind a
// proxy, as the try-out does behind its ingress: the stream ends, the proxy
// answers 502 while the server is down (a browser gives up on an EventSource
// for good after one), then a server with a new version answers. This spec
// runs its own server and a small proxy, both on ports past the evening
// server's, so the shared servers are never restarted. The proxy plays the new
// version by adding "-next" to the version the server says once it is back,
// on the stream, on health and in the page.
// Like every browser test it is not in `make check`.

const binary = process.env['E2E_BIN'];
const host = mainAddress.slice(0, mainAddress.lastIndexOf(':'));
const mainPort = Number(mainAddress.slice(mainAddress.lastIndexOf(':') + 1));
const appPort = mainPort + 2;
const proxyPort = mainPort + 3;
const proxyURL = `http://${host}:${proxyPort}`;

const state: { server?: ChildProcess; hasRestarted: boolean; said: string } = {
  hasRestarted: false,
  said: '',
};

function startServer() {
  state.said = '';
  state.server = spawn(binary ?? '', ['serve'], {
    stdio: ['ignore', 'pipe', 'pipe'],
    env: {
      ...process.env,
      DATABASE_URL: process.env['E2E_DATABASE_URL'] ?? '',
      LISTEN_ADDR: `${host}:${appPort}`,
      PUBLIC_URL: proxyURL,
      APP_ENV: 'test',
      CLOCK_FIXED: MORNING,
      DRAIN_DELAY: '0',
    },
  });
  const keep = (chunk: Buffer) => {
    state.said = (state.said + chunk.toString()).slice(-2000);
  };
  state.server.stdout?.on('data', keep);
  state.server.stderr?.on('data', keep);
}

async function stopServer() {
  const running = state.server;
  if (running?.exitCode !== null) return;
  const exited = new Promise((resolve) => running.once('exit', resolve));
  running.kill('SIGTERM');
  await exited;
}

async function serverIsUp() {
  for (let attempt = 0; attempt < 300; attempt++) {
    if (state.server?.exitCode !== null) break;
    try {
      const answer = await fetch(`http://${host}:${appPort}/api/v1/health`);
      if (answer.ok) return;
    } catch {
      // Not listening yet.
    }
    await new Promise((resolve) => setTimeout(resolve, 200));
  }
  throw new Error(`the server did not come up:\n${state.said}`);
}

/**
Forwards to the server; answers 502 when it is not there; after the restart,
says the version is the server's with "-next" on the stream and on health.
*/
const proxy = http.createServer((request, response) => {
  const upstream = http.request(
    {
      host,
      port: appPort,
      path: request.url,
      method: request.method,
      headers: request.headers,
    },
    (answer) => {
      const isVersioned =
        state.hasRestarted &&
        ['/api/v1/events', '/api/v1/health'].some((path) => request.url?.startsWith(path));
      // The page says its version too, and a screen reloads only onto a page
      // that is the version the server says.
      const isPage =
        state.hasRestarted && String(answer.headers['content-type']).startsWith('text/html');
      const headers = { ...answer.headers };
      if (isVersioned || isPage) delete headers['content-length'];
      response.writeHead(answer.statusCode ?? 502, headers);
      answer.on('data', (chunk: Buffer) => {
        const text = chunk.toString();
        const versioned = isVersioned ? text.replaceAll(/("version":"[^"]*)"/g, '$1-next"') : text;
        const out = isPage
          ? versioned.replace(/(<meta name="app-version" content="[^"]*)"/, '$1-next"')
          : versioned;
        response.write(isVersioned || isPage ? out : chunk);
      });
      answer.on('close', () => response.end());
    },
  );
  upstream.on('error', () => {
    if (!response.headersSent) response.writeHead(502, { 'content-type': 'text/plain' });
    response.end('Bad Gateway');
  });
  request.pipe(upstream);
});

test.describe('a new version on an open screen', () => {
  test.skip(!binary, 'needs the binary: run through make ui-e2e');

  test.beforeAll(async () => {
    if (test.info().project.name !== 'laptop') return;
    startServer();
    await serverIsUp();
    await new Promise<void>((resolve) => proxy.listen(proxyPort, host, resolve));
  });

  test.afterAll(async () => {
    await stopServer();
    if (proxy.listening) await new Promise((resolve) => proxy.close(resolve));
  });

  test('the wall and Admin reload after a restart behind a proxy', async ({
    browser,
  }, testInfo) => {
    test.skip(testInfo.project.name !== 'laptop', 'one size is enough');
    test.setTimeout(120_000);
    const context = await browser.newContext({ baseURL: proxyURL });
    const token = process.env['E2E_DEVICE_TOKEN'] ?? '';
    await context.addCookies([{ name: 'hd_device', value: token, url: proxyURL }]);
    const signedIn = await context.request.post('/api/v1/session/pin', {
      data: { pin: pins.parent },
    });
    expect(signedIn.ok(), "the seed parent's PIN signs in").toBe(true);

    try {
      const pages = await Promise.all(
        ['/today', '/admin'].map(async (path) => {
          const page = await context.newPage();
          const streaming = page.waitForResponse('**/api/v1/events');
          await page.goto(path);
          await streaming;
          return page;
        }),
      );

      await stopServer();
      // Long enough that the browser's own retry lands on the proxy's 502.
      await new Promise((resolve) => setTimeout(resolve, 6000));
      state.hasRestarted = true;
      const reloads = pages.map((page) => page.waitForEvent('load', { timeout: 60_000 }));
      startServer();
      await serverIsUp();
      await Promise.all(reloads);

      const admin = pages[1];
      if (!admin) throw new Error('no Admin page');
      await expect(admin.getByText(/^Server .*-next$/)).toBeVisible();
    } finally {
      // The device is the one every spec shares: leave nobody signed in on it.
      await context.request.delete('/api/v1/session/pin');
      await context.close();
    }
  });
});
