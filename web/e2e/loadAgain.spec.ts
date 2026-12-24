import http from 'node:http';
import type { AddressInfo } from 'node:net';
import { expect, test } from '@playwright/test';
import { WHOLE_MARK } from '../src/lib/wholeMark';
import { mainAddress } from './clock';

// The app's script does not arrive whole on a reload (the wall on Wi-Fi in the
// first seconds of a new server): the page stays the bare ground and nothing in
// the app runs to notice. public/loadAgain.js says so on the ground and loads
// the page again once the server answers. A small proxy in front of the test
// server breaks the index script one way per test, then serves it whole, and
// the wall must draw again with no tap. Like every browser test it is not in
// `make check`.

type Fault = 'cut' | 'stall' | '502' | 'html' | 'clean' | 'parses';

const host = mainAddress.slice(0, mainAddress.lastIndexOf(':'));
const mainPort = Number(mainAddress.slice(mainAddress.lastIndexOf(':') + 1));
const state: { fault: Fault | undefined } = { fault: undefined };

function forward(request: http.IncomingMessage, response: http.ServerResponse, path?: string) {
  const upstream = http.request(
    {
      host,
      port: mainPort,
      path: path ?? request.url,
      method: request.method,
      headers: request.headers,
    },
    (answer) => {
      response.writeHead(answer.statusCode ?? 502, answer.headers);
      answer.pipe(response);
    },
  );
  upstream.on('error', () => {
    if (!response.headersSent) response.writeHead(502, { 'content-type': 'text/plain' });
    response.end('Bad Gateway');
  });
  request.pipe(upstream);
}

// Half the script, then the connection closed (or held open, for a stall).
// Clean: that part sent as if it were all of it, a length to match. The part
// ends just past an open parenthesis near the middle, so it can never parse: a
// cut at the plain middle sometimes ends on a whole statement and parses, and
// then only the 30 s drawn wait starts the words (#794's build).
// Parses: all of it but the build's end mark. It parses and runs, so it
// stands in for a cut that parses, which would not draw: the words must come
// at the script's load, long before the drawn wait. This one goes on to draw,
// and the words go when it does.
function half(request: http.IncomingMessage, response: http.ServerResponse, fault: Fault) {
  http.get({ host, port: mainPort, path: request.url }, (answer) => {
    const chunks: Buffer[] = [];
    answer.on('data', (chunk: Buffer) => {
      chunks.push(chunk);
    });
    answer.on('end', () => {
      const whole = Buffer.concat(chunks);
      const part = whole.subarray(0, whole.lastIndexOf('(', Math.floor(whole.length / 2)) + 1);
      const markAt = whole.lastIndexOf(Buffer.from(WHOLE_MARK));
      // A build without the mark would pass this case with one byte less.
      if (fault === 'parses' && markAt === -1) throw new Error('the app script has no whole mark');
      const sent = fault === 'parses' ? whole.subarray(0, markAt) : part;
      response.writeHead(200, {
        'content-type': 'text/javascript',
        'content-length': String(
          fault === 'clean' || fault === 'parses' ? sent.length : whole.length,
        ),
      });
      if (fault === 'clean' || fault === 'parses') {
        response.end(sent);
        return;
      }
      response.write(part);
      if (fault === 'cut') request.socket.destroy();
    });
  });
}

const proxy = http.createServer((request, response) => {
  const isAppScript = /^\/assets\/index-[^/]+\.js$/.test(request.url ?? '');
  const fault = state.fault;
  if (!isAppScript || fault === undefined) {
    forward(request, response);
    return;
  }
  if (fault === '502') {
    response.writeHead(502, { 'content-type': 'text/plain' });
    response.end('Bad Gateway');
  } else if (fault === 'html') {
    // A proxy's fallback: the page itself where the script should be.
    forward(request, response, '/today');
  } else {
    half(request, response, fault);
  }
});

test.describe('the wall loads itself again when the app never arrives', () => {
  let proxyURL = '';

  test.beforeAll(async () => {
    if (test.info().project.name !== 'wall') return;
    await new Promise<void>((resolve) => proxy.listen(0, host, resolve));
    proxyURL = `http://${host}:${String((proxy.address() as AddressInfo).port)}`;
  });

  test.afterAll(async () => {
    proxy.closeAllConnections();
    if (proxy.listening) await new Promise((resolve) => proxy.close(resolve));
  });

  for (const fault of ['cut', 'stall', '502', 'html'] as const) {
    test(`after a ${fault} app script`, async ({ browser }, testInfo) => {
      test.skip(testInfo.project.name !== 'wall', 'one size is enough');
      // A stalled script is noticed only when the page has not drawn after 30 seconds.
      test.setTimeout(120_000);
      const context = await browser.newContext({ baseURL: proxyURL });
      const token = process.env['E2E_DEVICE_TOKEN'] ?? '';
      await context.addCookies([{ name: 'hd_device', value: token, url: proxyURL }]);
      const page = await context.newPage();
      try {
        state.fault = fault;
        await page.goto('/today', { waitUntil: 'commit' });
        const words = page.locator('#load-again-words', { hasText: /Loading again in \d+/ });
        await expect(words).toBeVisible({ timeout: 45_000 });
        expect(await page.locator('html[data-drawn]').count()).toBe(0);

        state.fault = undefined;
        await expect(page.getByRole('navigation', { name: 'Screens' })).toBeVisible({
          timeout: 30_000,
        });
        await expect(page.locator('html[data-drawn]')).toHaveCount(1);
        await expect(page.locator('#load-again')).toBeHidden();
        expect(await page.evaluate(() => sessionStorage.getItem('wall.loadAgainTries'))).toBeNull();
      } finally {
        state.fault = undefined;
        await context.close();
      }
    });
  }
  test('after a script that runs without its end mark, the words come at once', async ({
    browser,
  }, testInfo) => {
    test.skip(testInfo.project.name !== 'wall', 'one size is enough');
    test.setTimeout(90_000);
    const context = await browser.newContext({ baseURL: proxyURL });
    const token = process.env['E2E_DEVICE_TOKEN'] ?? '';
    await context.addCookies([{ name: 'hd_device', value: token, url: proxyURL }]);
    const page = await context.newPage();
    try {
      state.fault = 'parses';
      await page.goto('/today', { waitUntil: 'commit' });
      // Well inside the 30 s the drawn wait gives: only the missing end mark
      // starts the words this soon.
      await expect(page.locator('#load-again-words')).toHaveText(/Loading again in \d+/, {
        timeout: 10_000,
      });
      await expect(page.locator('#too-old')).toBeHidden();
      state.fault = undefined;
      await expect(page.locator('html[data-drawn]')).toHaveCount(1, { timeout: 30_000 });
      await expect(page.locator('#load-again')).toBeHidden();
    } finally {
      state.fault = undefined;
      await context.close();
    }
  });

  test('after a script cut short with a clean close, twice, on a wall that drew before', async ({
    browser,
  }, testInfo) => {
    test.skip(testInfo.project.name !== 'wall', 'one size is enough');
    // Two turns of the ladder: 10 s, then 30 s.
    test.setTimeout(150_000);
    const context = await browser.newContext({ baseURL: proxyURL });
    const token = process.env['E2E_DEVICE_TOKEN'] ?? '';
    await context.addCookies([{ name: 'hd_device', value: token, url: proxyURL }]);
    const page = await context.newPage();
    const dock = page.getByRole('navigation', { name: 'Screens' });
    const words = page.locator('#load-again-words');
    // A new version's script is a new address, never in the cache; this one
    // keeps its address, so the cache is turned off (routing does that).
    await page.route('**/*', (route) => route.continue());
    try {
      await page.goto('/today');
      await expect(dock).toBeVisible();
      // It does not parse: a too-old browser and a script cut short look the
      // same. This browser drew the app, so it is a failed load.
      state.fault = 'clean';
      await page.reload({ waitUntil: 'commit' });
      await expect(words).toHaveText(/Loading again in \d+/, { timeout: 30_000 });
      await expect(page.locator('#too-old')).toBeHidden();
      // Cut again after the first reload: the next wait is 30 s.
      await expect(words).toHaveText(/Loading again in (2\d|30)$/, { timeout: 30_000 });
      await expect(page.locator('#too-old')).toBeHidden();
      state.fault = undefined;
      await expect(dock).toBeVisible({ timeout: 45_000 });
    } finally {
      state.fault = undefined;
      await context.close();
    }
  });
});
