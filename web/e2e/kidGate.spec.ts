import { expect } from '@playwright/test';
import type { Page } from '@playwright/test';
import { test } from './wall';
import { pins } from './family';

// A kid's own PIN ask on the real binary. The ask draws before any board
// does, so it needs its own Mantine provider; a component test wraps one
// around everything and cannot see it missing.

async function fiId(page: Page) {
  const response = await page.request.get('/api/v1/people');
  const { people } = (await response.json()) as {
    people: { id: number; name: string }[];
  };
  const fi = people.find((person) => person.name === 'Fi');
  if (!fi) throw new Error('the seed has no Fi');
  return fi.id;
}

// Money's page is the parents' alone until a parent opens it. The ask is for
// a family that has, so a parent does that here and puts it back after.
test.describe.configure({ mode: 'serial' });
test.beforeEach(async ({ page }) => {
  await page.request.post('/api/v1/session/pin', { data: { pin: pins.parent } });
  const opened = await page.request.put('/api/v1/visibility/money.page', {
    data: { audience: 'everyone', personIds: [] },
  });
  expect(opened.ok()).toBe(true);
  await page.request.delete('/api/v1/session/pin');
});
test.afterEach(async ({ page }) => {
  await page.request.post('/api/v1/session/pin', { data: { pin: pins.parent } });
  await page.request.delete('/api/v1/visibility/money.page');
  await page.request.delete('/api/v1/session/pin');
});

const sizes = [
  { name: 'wall', width: 2560, height: 1440 },
  { name: 'laptop', width: 1366, height: 768 },
  { name: 'phone', width: 390, height: 844 },
] as const;

for (const size of sizes) {
  test(`a kid's own PIN is asked for at ${size.name} size, and no Money is fetched`, async ({
    page,
  }, info) => {
    const money: string[] = [];
    page.on('request', (request) => {
      if (
        request.url().includes('/api/') &&
        /\/money\/kid|boards\/money\.kid/.test(request.url())
      ) {
        money.push(request.url());
      }
    });
    await page.setViewportSize({ width: size.width, height: size.height });
    await page.goto(`/money?kid=${await fiId(page)}`);
    await expect(page.getByRole('dialog').getByText("Fi's PIN")).toBeVisible();
    await expect(page.getByText('Tap your PIN to open your money')).toBeVisible();
    // The page's frame is behind the ask, dimmed, with none of Fi's money on it.
    await expect(page.getByRole('heading', { name: "Fi's money" })).toBeAttached();
    // On a phone the header folds its controls under More, so the link is there but hidden.
    // The dock has a Today too: the page's own is the one in the header.
    await expect(
      page
        .locator('[data-screen-header]')
        .getByRole('link', { name: 'Today', includeHidden: true }),
    ).toBeAttached();
    await page.screenshot({
      path: info.outputPath(`kid-ask-${size.name}.png`),
    });
    expect(money).toEqual([]);
  });
}

/**
Every family-budget and board read the page asks for, by path, from now on.
*/
function watchReads(page: Page) {
  const asked: string[] = [];
  page.on('request', (request) => {
    const path = new URL(request.url()).pathname;
    if (path === '/api/v1/money/budget' || path.startsWith('/api/v1/boards/')) asked.push(path);
  });
  return asked;
}

/**
Waits for Fi's own tiles to draw with her money, which needs her board and her
answer, and then for the page to go quiet. Her heading is no sign: it is drawn
behind the PIN pad before anything of hers is read, and a page that was already
quiet once is quiet to Playwright at once.
*/
async function fiTilesDrawn(page: Page) {
  // The seed gives Fi spending money, so her buys tile has its week of marks.
  await expect(page.getByRole('img', { name: /^Days this week with a buy/ })).toBeVisible();
  await page.waitForLoadState('networkidle');
}

/**
Her board is the one Money board read, and the budget never is. A fresh page
has nothing cached, so her board was read here; whether once, or twice when a
prefetch read it first, is not what this asks. The boards behind her dock
(Today, Calendar, Meals) are read ahead as her, which is hers to see.
*/
function onlyHerBoard(asked: readonly string[], id: number) {
  expect(asked).not.toContain('/api/v1/money/budget');
  expect([...new Set(asked)].filter((path) => path.startsWith('/api/v1/boards/money'))).toEqual([
    `/api/v1/boards/money.kid.${String(id)}`,
  ]);
}

test("Fi's own Money page at the wall asks only for her board, never the budget", async ({
  page,
}) => {
  const id = await fiId(page);
  const asked = watchReads(page);
  await page.goto(`/money?kid=${String(id)}`);
  const pad = page.getByRole('dialog');
  for (const digit of pins.kid) await pad.getByRole('button', { name: digit }).click();
  await pad.getByRole('button', { name: 'OK' }).click();
  await expect(page.getByRole('heading', { name: "Fi's money" })).toBeVisible();
  await fiTilesDrawn(page);
  onlyHerBoard(asked, id);
});

test("Fi's own Money page on her phone asks only for her board, never the budget", async ({
  page,
}) => {
  const id = await fiId(page);
  const signedIn = await page.request.post('/api/v1/session/pin', {
    data: { pin: pins.kid, personId: id },
  });
  expect(signedIn.ok()).toBe(true);
  await page.setViewportSize({ width: 390, height: 844 });
  const asked = watchReads(page);
  await page.goto('/money');
  await expect(page.getByRole('heading', { name: "Fi's money" })).toBeVisible();
  await fiTilesDrawn(page);
  onlyHerBoard(asked, id);
  await page.request.delete('/api/v1/session/pin');
});
