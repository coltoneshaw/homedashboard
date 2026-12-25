import { expect } from '@playwright/test';
import type { Page } from '@playwright/test';
import type { MoneyBudget } from '../src/lib/wire';
import { test } from './wall';

// Money on the real binary: the page is the parents' alone, and what it
// shows is shares and words, never an amount. A component test answers with
// fixtures; only here is the real server's answer (an empty budget, a year
// with nothing kept) drawn. Screenshots go to test-results for the board
// check at wall, laptop and phone size.

const sizes = [
  { name: 'wall', width: 1920, height: 1080 },
  { name: 'laptop', width: 1366, height: 768 },
  { name: 'phone', width: 390, height: 844 },
] as const;

test('a wall with nobody signed in is not given the budget', async ({ page }) => {
  const budget = await page.request.get('/api/v1/money/budget');
  expect(budget.ok()).toBe(true);
  // A category is the parents' alone until one of them says. The seed gives
  // the Emergency fund to everyone, and nothing else.
  const body = (await budget.json()) as MoneyBudget;
  expect(body.categories.map((c) => c.name)).toEqual(['Emergency fund']);
});

// The budget connection is a YNAB sign-in the e2e server cannot make, and
// the shared layer hides every Money tile without one. The server's own
// budget (the seed's sample months) is real; only the connection's state is
// answered here, so the board can be drawn and checked.
async function connectBudget(page: Page) {
  await page.route('**/api/v1/integrations/states', (route) =>
    route.fulfill({
      json: { states: [{ key: 'ynab', name: 'YNAB', state: 'connected' }] },
    }),
  );
}

const tiles = [
  'Budget used',
  'Days left',
  'Where the money went',
  'Against the limits',
  'All savings',
  'Spending day by day',
];

for (const size of sizes) {
  test(`a parent opens Money at ${size.name} size: all ten tiles, amounts after the PIN`, async ({
    page,
    asParent,
  }, info) => {
    test.skip(info.project.name !== 'wall', 'the three sizes are set in the test itself');
    expect(asParent).toBeUndefined();
    await connectBudget(page);
    await page.setViewportSize({ width: size.width, height: size.height });
    await page.goto('/money');
    await expect(page.getByRole('heading', { name: /^Money( · .*)?$/ })).toBeVisible();
    for (const tile of tiles) {
      await expect(page.getByText(tile, { exact: true }).first()).toBeAttached();
    }
    await expect(page.getByText(/\$[\d,]+ of \$[\d,]+/).first()).toBeVisible();
    await page.screenshot({
      path: info.outputPath(`money-${size.name}-numbers.png`),
      fullPage: true,
    });
  });
}

test('Money is no page for the wall once the PIN is gone', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  await connectBudget(page);
  await page.goto('/money');
  await expect(page.getByText('Budget used', { exact: true }).first()).toBeAttached();
  const out = await page.request.delete('/api/v1/session/pin');
  expect(out.ok()).toBe(true);
  await page.reload();
  await expect(page.getByRole('heading', { name: 'Page not found' })).toBeVisible();
  await expect(page.getByText('Budget used', { exact: true })).toHaveCount(0);
});

// A reader who may open Money but is not a parent gets shares only: the
// server's own answer with its amounts left out, as it leaves them out.
function withoutAmounts(value: unknown): unknown {
  if (Array.isArray(value)) return value.map((each) => withoutAmounts(each));
  if (value && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value)
        .filter(
          ([key]) =>
            ![
              'amounts',
              'spentCents',
              'savedCents',
              'targetCents',
              'inCents',
              'outCents',
              'perDayCents',
              'amountCents',
              'previousAmountCents',
              'balanceCents',
            ].includes(key),
        )
        .map(([key, inner]) => [key, withoutAmounts(inner)]),
    );
  }
  return value;
}

for (const size of sizes) {
  test(`Money at ${size.name} size draws shares only when the response has no amounts`, async ({
    page,
    asParent,
  }, info) => {
    test.skip(info.project.name !== 'wall', 'the three sizes are set in the test itself');
    expect(asParent).toBeUndefined();
    await connectBudget(page);
    await page.route('**/api/v1/money/budget', async (route) => {
      const response = await route.fetch();
      await route.fulfill({ response, json: withoutAmounts(await response.json()) });
    });
    await page.route('**/api/v1/money/coming', async (route) => {
      const response = await route.fetch();
      await route.fulfill({ response, json: withoutAmounts(await response.json()) });
    });
    await page.route('**/api/v1/money/accounts', async (route) => {
      const response = await route.fetch();
      await route.fulfill({ response, json: withoutAmounts(await response.json()) });
    });
    // A reader who is not a parent is sent no waiting items, as the server leaves them out.
    await page.route('**/api/v1/money/review', async (route) => {
      const response = await route.fetch();
      const { items: _items, ...counts } = (await response.json()) as Record<string, unknown>;
      await route.fulfill({ response, json: withoutAmounts(counts) });
    });
    await page.setViewportSize({ width: size.width, height: size.height });
    await page.goto('/money');
    await expect(page.getByRole('heading', { name: /^Money( · .*)?$/ })).toBeVisible();
    for (const tile of tiles) {
      await expect(page.getByText(tile, { exact: true }).first()).toBeAttached();
    }
    await page.screenshot({ path: info.outputPath(`money-${size.name}.png`), fullPage: true });
    const text = await page.locator('body').innerText();
    expect(text).not.toMatch(/[$£€]\s?\d/);
    expect(text).not.toMatch(/\d[\d,]*\.\d{2}\b/);
  });
}

test('the wall with nobody signed in reads the budget as shares, never an amount', async ({
  page,
}) => {
  const budget = await page.request.get('/api/v1/money/budget');
  expect(budget.ok()).toBe(true);
  expect(JSON.stringify(await budget.json())).not.toMatch(/amounts|milli|cents/i);
});

test('a parent reads the budget with its amounts', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  const budget = await page.request.get('/api/v1/money/budget');
  expect(budget.ok()).toBe(true);
  const body = (await budget.json()) as MoneyBudget;
  expect(body.month).toMatch(/^\d{4}-\d{2}-01$/);
  expect(body.day).toBeGreaterThan(0);
  expect(body.days).toBeGreaterThanOrEqual(28);
  expect(body.gone).toBe(Math.floor((body.day * 100) / body.days));
  expect(body.spending[0]).toHaveProperty('spentCents');
  // Signed out again, the same wall is back to shares.
  const out = await page.request.delete('/api/v1/session/pin');
  expect(out.ok()).toBe(true);
  const after = await page.request.get('/api/v1/money/budget');
  expect(JSON.stringify(await after.json())).not.toMatch(/amounts|milli|cents/i);
});

// Two months whose left-over amounts are five figures: +$12,913 beside
// -$1,022. The tile sets them short when they would touch; no two may.
const bigMonths = [
  { month: '2026-10-01', inOutPercent: 40, inCents: 3_200_000, outCents: 1_908_700 },
  { month: '2026-11-01', inOutPercent: 110, inCents: 1_000_000, outCents: 1_102_200 },
  { month: '2026-12-01', inOutPercent: 60, inCents: 3_200_000, outCents: 1_908_700 },
];

for (const width of [390, 320, 1920]) {
  test(`Money in and out at ${width} px: no two left-over amounts touch`, async ({
    page,
    asParent,
  }) => {
    test.skip(test.info().project.name !== 'wall', 'the sizes are set in the test itself');
    expect(asParent).toBeUndefined();
    await connectBudget(page);
    await page.route('**/api/v1/money/budget', async (route) => {
      const response = await route.fetch();
      const budget = (await response.json()) as MoneyBudget;
      await route.fulfill({
        response,
        json: { ...budget, flow: { ...budget.flow, months: bigMonths } },
      });
    });
    await page.setViewportSize({ width, height: width < 800 ? 844 : 1080 });
    await page.goto('/money');
    await expect(page.getByText('Money in and out', { exact: true }).first()).toBeAttached();
    // The amounts draw after the heading: wait for two of them before measuring.
    await expect(page.locator('[data-leftover]').nth(1)).toBeVisible();
    const rects = await page.evaluate<{ left: number; right: number }[]>(`(() => {
      const nodes = [...document.querySelectorAll('[data-leftover]')].filter((n) => n.getClientRects().length > 0);
      return nodes.map((n) => { const r = n.getBoundingClientRect(); return { left: r.left, right: r.right }; });
    })()`);
    expect(rects.length).toBeGreaterThan(1);
    for (const [at, rect] of rects.entries()) {
      const next = rects[at + 1];
      if (next) expect(rect.right).toBeLessThanOrEqual(next.left);
    }
  });
}
