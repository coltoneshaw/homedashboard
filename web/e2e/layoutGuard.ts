import { type Page } from '@playwright/test';
import { measure, measureDock, measureEmptyPages } from '../scripts/layoutMeasure.mjs';
import type { LayoutFault } from '../scripts/layoutMeasure.mjs';

// The layout guard's measures, shared by the fixed morning (layout.spec.ts) and
// the other seeded days (layoutDays.spec.ts). The page measures are the layout
// report's own (scripts/layoutMeasure.mjs).

export const SIZES = [
  [2560, 1440],
  [1920, 1080],
  [1600, 900],
  [1440, 900],
  [1280, 800],
  [1100, 800],
  [1024, 768],
  [900, 900],
  [768, 1024],
  [600, 900],
  [480, 844],
  [390, 844],
] as const;

/**
A tile that fails today for another task: the day it was measured on (the
names in clock.ts DAYS, 'mon' for the fixed morning), the page, the size, the
tile's heading and the task. Only that tile's faults at that size on that day
are held; anything else on the page still fails. The guard fails when a held
tile PASSES, so the list shrinks on its own.
*/
export interface Hold {
  day: string;
  path: string;
  size: string;
  tile: string;
  task: string;
}

const HELD: readonly Hold[] = [
  { day: 'tue', path: '/meals', size: '900x900', tile: 'THIS WEEK', task: 't768' },
  { day: 'thu', path: '/meals', size: '600x900', tile: 'THIS WEEK', task: 't768' },
  { day: 'thu', path: '/meals', size: '480x844', tile: 'THIS WEEK', task: 't768' },
  { day: 'wed', path: '/today', size: '480x844', tile: 'THIS WEEK', task: 't769' },
  { day: 'wed', path: '/today', size: '390x844', tile: 'THIS WEEK', task: 't769' },
];

/**
The pages the server sends a parent, plus the boards a parent made.
*/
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
export async function isSettledIn(page: Page): Promise<boolean> {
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
  'a button is over the',
];

export async function faultsOf(page: Page): Promise<LayoutFault[]> {
  const found = await page.evaluate(measure);
  const dock = await page.evaluate(measureDock);
  const empty = await page.evaluate(measureEmptyPages);
  return [...found.faults, ...dock, ...empty].filter((f) =>
    GUARDED.some((start) => f.fault.startsWith(start)),
  );
}

/**
Every page at every size on one seeded day: what fails, one line each, with
the holds for that day applied. A held page that is missing is a failure too.
*/
export async function measureTheDay(page: Page, day: string): Promise<string[]> {
  const paths = await pagesOnTheSeed(page);
  const holds = HELD.filter((h) => h.day === day);
  const failures = holds
    .filter((h) => !paths.includes(h.path))
    .map((h) => `${day}: held ${h.path} is not a page (${h.task})`);
  for (const [width, height] of SIZES) {
    await page.setViewportSize({ width, height });
    for (const path of paths) {
      await page.goto(path);
      const isSettled = await isSettledIn(page);
      const size = `${width}x${height}`;
      const at = `${day} ${path} at ${size}`;
      const faults = await faultsOf(page);
      if (!isSettled) failures.push(`${at}: still loading after 15 s`);
      const held = holds.filter((h) => h.path === path && h.size === size);
      const isHeld = (f: LayoutFault) => held.some((h) => f.tile.includes(h.tile));
      for (const h of held)
        if (faults.every((f) => !f.tile.includes(h.tile)))
          failures.push(`${at}: ${h.tile} passes: take it off the held list (${h.task})`);
      for (const f of faults) if (!isHeld(f)) failures.push(`${at}: ${f.tile}: ${f.fault}`);
    }
  }
  return failures;
}
