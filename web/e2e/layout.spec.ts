import { expect, type Page } from '@playwright/test';
import { test } from './wall';

// A guard: no page scrolls sideways and no tile runs past its box, at the seven
// sizes. SKELETON: the page measures are lifted from scripts/layoutReport.mjs
// into e2e/layoutMeasure.ts once #701 has changed what a board is; until then
// only the sideways check runs.

const SIZES = [
  [2560, 1440],
  [1920, 1080],
  [1440, 900],
  [1280, 800],
  [1024, 768],
  [768, 1024],
  [390, 844],
] as const;

// Pages that fail today for another owner: path, size, open issue. The spec
// fails when a held page PASSES, so the list shrinks on its own.
const HELD: readonly { path: string; size: string; issue: number }[] = [
  // { path: '/house', size: '390x844', issue: 704 },
];

async function pagesOnTheSeed(page: Page): Promise<string[]> {
  const sent = (await (await page.request.get('/api/v1/modules')).json()) as {
    modules: { isEnabled: boolean; pages: string[] }[];
  };
  const out = new Set<string>();
  for (const m of sent.modules) {
    if (!m.isEnabled) continue;
    for (const raw of m.pages) out.add(raw.replace(/\/\*$/, '').replace(/\/:\w+\??/g, '') || '/');
  }
  return [...out];
}

// Settled: the page's main region is not busy (no read is on its first load)
// and the fonts are in. No waiting on time.
async function settled(page: Page) {
  await page.locator('main:not([aria-busy])').waitFor();
  await page.evaluate(async () => {
    await document.fonts.ready;
  });
}

async function sideways(page: Page): Promise<number> {
  return page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
}

test('no page scrolls sideways at the seven sizes', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  const paths = await pagesOnTheSeed(page);
  const failures: string[] = [];
  for (const [width, height] of SIZES) {
    await page.setViewportSize({ width, height });
    for (const path of paths) {
      await page.goto(path);
      await settled(page);
      const past = await sideways(page);
      const isHeld = HELD.some((h) => h.path === path && h.size === `${width}x${height}`);
      if (past > 0 && !isHeld) failures.push(`${path} at ${width}x${height}: ${past}px sideways`);
      if (past <= 0 && isHeld)
        failures.push(`${path} at ${width}x${height} passes: take it off the held list`);
    }
  }
  expect(failures, failures.join('\n')).toEqual([]);
});

test('the held list names pages that exist', async ({ page }) => {
  const paths = await pagesOnTheSeed(page);
  for (const held of HELD) expect(paths, `held ${held.path} (#${held.issue})`).toContain(held.path);
});
