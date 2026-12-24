import { expect, test } from '@playwright/test';
import { pins } from './family';
import { binary, proxyURL, restartAsNext, startBoth, stopBoth } from './restart';

// An open screen picks up a new version after the server restarts behind a
// proxy (e2e/restart.ts says how the proxy plays one).
// Like every browser test it is not in `make check`.

test.describe('a new version on an open screen', () => {
  test.skip(!binary, 'needs the binary: run through make ui-e2e');

  test.beforeAll(async () => {
    if (test.info().project.name !== 'laptop') return;
    await startBoth();
  });

  test.afterAll(async () => {
    await stopBoth();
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

      const reloads = pages.map((page) => page.waitForEvent('load', { timeout: 60_000 }));
      await restartAsNext();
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
