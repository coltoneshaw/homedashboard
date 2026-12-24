import { expect, test, type Browser, type Page } from '@playwright/test';
import { binary, proxyURL, restartAsNext, startBoth, stopBoth } from './restart';

// Every page the server lists draws something after the wall updates itself
// onto a new version: a tile, or the page's own content, not only the dock.
// One restart serves every page, which is honest: each page hears the new
// version on its own stream and reloads itself, as the wall does. Each page
// is in its own browser context, because a browser keeps six connections to
// one host and every open page holds one for its stream.
// Like every browser test it is not in `make check`.

/**
The wall project's size.
*/
const WALL = { width: 2560, height: 1440 };

/**
The pages the server lists for the enrolled wall, each as a path with its
parameters taken off, as layout.spec.ts reads them.
*/
async function pagesTheServerLists(browser: Browser): Promise<string[]> {
  const context = await enrolled(browser);
  try {
    const reply = await context.request.get('/api/v1/modules');
    const sent = (await reply.json()) as { modules: { isEnabled: boolean; pages: string[] }[] };
    const out = new Set<string>();
    for (const m of sent.modules) {
      if (!m.isEnabled) continue;
      for (const raw of m.pages)
        out.add(raw.replace(/\/\*$/, '').replaceAll(/\/:\w+\??/g, '') || '/');
    }
    return [...out];
  } finally {
    await context.close();
  }
}

/**
A browser context the family has enrolled, at the wall's size, on the proxy.
*/
async function enrolled(browser: Browser) {
  const context = await browser.newContext({ baseURL: proxyURL, viewport: WALL });
  const token = process.env['E2E_DEVICE_TOKEN'] ?? '';
  await context.addCookies([{ name: 'hd_device', value: token, url: proxyURL }]);
  // A real new version has new file names, so nothing of the old one is in
  // the cache. Here the files keep their names: a route turns the cache off,
  // so the reload fetches every file from the new server.
  await context.route('**/*', (route) => route.continue());
  return context;
}

/**
Whether the page drew something of its own: its main region is not busy, and
it holds a tile or visible text outside the header and the dock.
*/
async function hasDrawn(page: Page): Promise<boolean> {
  const own = page.locator(
    'main > :not([data-screen-header]):not([aria-hidden="true"]):not(:has(nav))',
  );
  try {
    await page.locator('main:not([aria-busy])').waitFor({ timeout: 15_000 });
    await own
      .locator('[data-tile]')
      .or(own.filter({ hasText: /\S/ }))
      .first()
      .waitFor({ state: 'visible', timeout: 15_000 });
    return true;
  } catch {
    return false;
  }
}

test.describe('every page after the wall updates itself', () => {
  test.skip(!binary, 'needs the binary: run through make ui-e2e');

  test.beforeAll(async () => {
    if (test.info().project.name !== 'wall') return;
    await startBoth();
  });

  test.afterAll(async () => {
    await stopBoth();
  });

  test('draws a tile or its own content', async ({ browser }, testInfo) => {
    test.skip(testInfo.project.name !== 'wall', 'the wall is the screen that updates itself');
    test.setTimeout(180_000);
    const paths = await pagesTheServerLists(browser);
    expect(paths.length, 'the server lists pages').toBeGreaterThan(0);
    const opened = await Promise.all(
      paths.map(async (path) => {
        const context = await enrolled(browser);
        const page = await context.newPage();
        const streaming = page.waitForResponse('**/api/v1/events');
        await page.goto(path);
        await streaming;
        return { path, page, context };
      }),
    );
    try {
      const reloads = opened.map(({ page }) => page.waitForEvent('load', { timeout: 90_000 }));
      await restartAsNext();
      await Promise.all(reloads);
      const checked = await Promise.all(
        opened.map(async ({ path, page }) => ({ path, isDrawn: await hasDrawn(page) })),
      );
      const blank = checked.filter(({ isDrawn }) => !isDrawn).map(({ path }) => path);
      expect(blank, 'pages that drew nothing after the update').toEqual([]);
    } finally {
      await Promise.all(opened.map(({ context }) => context.close()));
    }
  });
});
