import { expect, type Page } from '@playwright/test';
import { measure, measureDock, measureEmptyPages } from '../scripts/layoutMeasure.mjs';
import type { LayoutFault } from '../scripts/layoutMeasure.mjs';
import { test } from './wall';

// A guard: no page scrolls sideways and no tile runs past its box, at the seven
// sizes. The page measures are the layout report's own (scripts/layoutMeasure.mjs).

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
const HELD: readonly { path: string; size: string; issue: number }[] = [];

async function pagesOnTheSeed(page: Page): Promise<string[]> {
  const reply = await page.request.get('/api/v1/modules');
  const sent = (await reply.json()) as {
    modules: { isEnabled: boolean; pages: string[] }[];
  };
  const out = new Set<string>();
  for (const m of sent.modules) {
    if (!m.isEnabled) continue;
    for (const raw of m.pages)
      out.add(raw.replace(/\/\*$/, '').replaceAll(/\/:\w+\??/g, '') || '/');
  }
  // The boards a parent made are pages too, and /modules does not list them.
  const made = await page.request.get('/api/v1/made-boards');
  const boards = (await made.json()) as { boards: { key: string }[] };
  for (const b of boards.boards) out.add(`/boards/${b.key}`);
  return [...out];
}

// Settled: the page's main region is not busy (no read is on its first load)
// and the fonts are in. No waiting on time: a page that is still busy after 15 s
// is told as a failure, not waited for.
async function isSettledIn(page: Page): Promise<boolean> {
  try {
    await page.locator('main:not([aria-busy])').waitFor({ timeout: 15_000 });
  } catch {
    return false;
  }
  await page.waitForFunction("document.fonts.status === 'loaded'");
  return true;
}

// What the guard fails on: the page scrolls sideways, a tile's content is past
// its box (spills, cut, sliced, hidden) or a tile's foot is under the dock. The
// report prints more kinds (overlap, truncated words, small pictures); they are
// not this guard's.
const GUARDED = [
  'scrolls sideways',
  'spills',
  'cut',
  'sliced:',
  'hidden:',
  'foot under the dock',
  'covered by the dock',
  'empty before the last page',
];

async function faultsOf(page: Page): Promise<LayoutFault[]> {
  const found = await page.evaluate(measure);
  const dock = await page.evaluate(measureDock);
  const empty = await page.evaluate(measureEmptyPages);
  return [...found.faults, ...dock, ...empty].filter((f) =>
    GUARDED.some((start) => f.fault.startsWith(start)),
  );
}

test('no page scrolls sideways or overflows a tile at the seven sizes', async ({
  page,
  asParent,
}, info) => {
  // It sets its own sizes, so one project runs it, not three.
  test.skip(info.project.name !== 'wall', 'it sets the sizes itself');
  test.setTimeout(240_000);
  expect(asParent).toBeUndefined();
  const paths = await pagesOnTheSeed(page);
  const failures: string[] = [];
  for (const [width, height] of SIZES) {
    await page.setViewportSize({ width, height });
    for (const path of paths) {
      await page.goto(path);
      const isSettled = await isSettledIn(page);
      const size = `${width}x${height}`;
      const faults = await faultsOf(page);
      if (!isSettled) failures.push(`${path} at ${size}: still loading after 15 s`);
      const held = HELD.find((h) => h.path === path && h.size === size);
      if (held && faults.length === 0)
        failures.push(`${path} at ${size} passes: take it off the held list (#${held.issue})`);
      if (!held) for (const f of faults) failures.push(`${path} at ${size}: ${f.tile}: ${f.fault}`);
    }
  }
  expect(failures, failures.join('\n')).toEqual([]);
});

test('the held list names pages that exist', async ({ page }) => {
  const paths = await pagesOnTheSeed(page);
  for (const held of HELD) expect(paths, `held ${held.path} (#${held.issue})`).toContain(held.path);
});

// The same measures with Arrange on and the first tile picked: the corner pill
// sits above the dock inside the window, the picked tile's controls stay in
// its box, and nothing scrolls sideways.
const ARRANGED = ['/today', '/boards/kitchen'];

// Held while arranging only: the page is fine plain. Like HELD, the test fails when one passes.
const HELD_ARRANGED: readonly { path: string; size: string; issue: number }[] = [
  { path: '/today', size: '390x844', issue: 805 },
];

test('arranging a board with a tile picked fits at the seven sizes', async ({
  page,
  asParent,
}, info) => {
  test.skip(info.project.name !== 'wall', 'it sets the sizes itself');
  test.setTimeout(240_000);
  expect(asParent).toBeUndefined();
  const failures: string[] = [];
  for (const [width, height] of SIZES) {
    await page.setViewportSize({ width, height });
    for (const path of ARRANGED) {
      await page.goto(path);
      const size = `${width}x${height}`;
      if (!(await isSettledIn(page))) {
        failures.push(`${path} at ${size}: still loading after 15 s`);
        continue;
      }
      // On a phone the Arrange button is under More controls.
      const more = page.getByRole('button', { name: 'More controls' });
      if (await more.isVisible()) await more.click();
      await page.getByRole('button', { name: 'Arrange' }).click();
      const pill = page.getByRole('toolbar', { name: 'Arranging' });
      await pill.waitFor();
      const pick = page.locator('[data-placement] [data-pick]').first();
      if ((await pick.count()) > 0) await pick.click();
      // Measured at rest: the pick's lift and the pill's arrival are transitions.
      await isSettledIn(page);
      await page.waitForFunction(
        "document.getAnimations().every((each) => each.playState !== 'running')",
      );
      const dock = await page.locator('[data-dock]').boundingBox();
      const box = await pill.boundingBox();
      if (box && dock) {
        if (box.x + box.width > width + 1 || box.x < 0)
          failures.push(`${path} at ${size}: the pill is outside the window`);
        if (box.y + box.height > dock.y + 1)
          failures.push(`${path} at ${size}: the pill is over the dock`);
      } else failures.push(`${path} at ${size}: no pill or no dock`);
      const faults = await faultsOf(page);
      if (!isSettled) failures.push(`${path} at ${size}: still loading after 15 s`);
      const held = HELD.find((h) => h.path === path && h.size === size);
      if (held && faults.length === 0)
        failures.push(`${path} at ${size} passes: take it off the held list (#${held.issue})`);
      if (!held) for (const f of faults) failures.push(`${path} at ${size}: ${f.tile}: ${f.fault}`);
    }
  }
  expect(failures, failures.join('\n')).toEqual([]);
});

test('the held list names pages that exist', async ({ page }) => {
  const paths = await pagesOnTheSeed(page);
  for (const held of HELD) expect(paths, `held ${held.path} (#${held.issue})`).toContain(held.path);
});

// The same measures with Arrange on and the first tile picked: the corner pill
// sits above the dock inside the window, the picked tile's controls stay in
// its box, and nothing scrolls sideways.
const ARRANGED = ['/today', '/boards/kitchen'];

// Held while arranging only: the page is fine plain. Like HELD, the test fails when one passes.
const HELD_ARRANGED: readonly { path: string; size: string; issue: number }[] = [
  { path: '/today', size: '390x844', issue: 805 },
];

test('arranging a board with a tile picked fits at the seven sizes', async ({
  page,
  asParent,
}, info) => {
  test.skip(info.project.name !== 'wall', 'it sets the sizes itself');
  test.setTimeout(240_000);
  expect(asParent).toBeUndefined();
  const failures: string[] = [];
  for (const [width, height] of SIZES) {
    await page.setViewportSize({ width, height });
    for (const path of ARRANGED) {
      await page.goto(path);
      const size = `${width}x${height}`;
      if (!(await isSettledIn(page))) {
        failures.push(`${path} at ${size}: still loading after 15 s`);
        continue;
      }
      // On a phone the Arrange button is under More controls.
      const more = page.getByRole('button', { name: 'More controls' });
      if (await more.isVisible()) await more.click();
      await page.getByRole('button', { name: 'Arrange' }).click();
      const pill = page.getByRole('toolbar', { name: 'Arranging' });
      await pill.waitFor();
      const pick = page.locator('[data-placement] [data-pick]').first();
      if ((await pick.count()) > 0) await pick.click();
      // Measured at rest: the pick's lift and the pill's arrival are transitions.
      await isSettledIn(page);
      await page.waitForFunction(
        "document.getAnimations().every((each) => each.playState !== 'running')",
      );
      const dock = await page.locator('[data-dock]').boundingBox();
      const box = await pill.boundingBox();
      if (!box || !dock) failures.push(`${path} at ${size}: no pill or no dock`);
      else {
        if (box.x + box.width > width + 1 || box.x < 0)
          failures.push(`${path} at ${size}: the pill is outside the window`);
        if (box.y + box.height > dock.y + 1)
          failures.push(`${path} at ${size}: the pill is over the dock`);
      }
      const faults = await faultsOf(page);
      const held = HELD_ARRANGED.find((h) => h.path === path && h.size === size);
      if (held && faults.length === 0)
        failures.push(
          `${path} at ${size} passes while arranging: take it off the held list (#${held.issue})`,
        );
      if (!held) for (const f of faults) failures.push(`${path} at ${size}: ${f.tile}: ${f.fault}`);
    }
  }
  expect(failures, failures.join('\n')).toEqual([]);
});
