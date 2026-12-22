import { expect } from '@playwright/test';
import type { Page } from '@playwright/test';
import { eveningURL } from './clock';
import { family } from './family';
import { test } from './wall';

// The Today journey on the seeded family, at wall and phone size (the
// config's projects; laptop runs it too). The household's clock is fixed, by
// `playwright.config.ts`: Monday 14 December 2026 at 07:30 on the server
// under test, and 19:30 the same day on a second server for the evening.
// The seed's events are relative to that day: Jo's school run at 8:00 and
// Alex's stand-up at 9:00 today, Alex's eye test at 9:00 and Jo's swim class
// at 16:00 tomorrow.

const evening = eveningURL;
// A tile has no role to find it by: it is the smallest box holding its label and a row of it.
const tile = (page: Page, label: string, row: string) =>
  page
    .locator('div')
    .filter({ has: page.getByText(label, { exact: true }) })
    .filter({ has: page.getByText(row, { exact: true }) })
    .last();
// A leave time is the large time on a row of Leave times; the Day tile has none.
const leaveTime = (page: Page, time: string) =>
  page.getByRole('heading', { level: 2, name: time, exact: true });

// Runs in the page; e2e has no DOM types, so it is a string. A text in Leave times
// or Dinner tonight is cut when the glyphs it draws reach past its tile (the box
// three levels above the tile's label), or when its own box is too narrow for it.
const findCut = `(() => {
  const out = [];
  const tiles = { 'Leave times': /^(Jo|Alex|\\d{1,2}:\\d{2}|in .+)$/, 'Dinner tonight': /\\S/ };
  for (const [label, wanted] of Object.entries(tiles)) {
    const name = [...document.querySelectorAll('p, span, div')].find(
      (el) => el.children.length === 0 && el.textContent === label,
    );
    const tile = name && name.parentElement && name.parentElement.parentElement && name.parentElement.parentElement.parentElement;
    if (!tile) {
      out.push('no ' + label + ' tile');
      continue;
    }
    const box = tile.getBoundingClientRect();
    for (const el of tile.querySelectorAll('h2, p, span')) {
      const text = (el.textContent || '').trim();
      if (el.children.length > 0 || text === label || !wanted.test(text)) continue;
      // A visually hidden label is one pixel wide on purpose.
      if (el.clientWidth <= 1) continue;
      const range = document.createRange();
      range.selectNodeContents(el);
      const drawn = range.getBoundingClientRect();
      if (
        drawn.left < box.left - 1 ||
        drawn.right > box.right + 1 ||
        drawn.bottom > box.bottom + 1 ||
        el.scrollWidth > el.clientWidth + 1
      ) {
        out.push(label + ': "' + text + '"');
      }
    }
  }
  return out;
})()`;

test.describe('Today on the seeded family', () => {
  test('opens on real data: the day, dinner, the week and one card per person', async ({
    page,
  }) => {
    await page.goto('/today');
    await expect(page.getByText('Monday, December 14')).toBeVisible();
    await expect(page.getByText('Dinner tonight')).toBeVisible();
    await expect(page.getByText('This week').first()).toBeVisible();
    for (const person of family) {
      await expect(
        page.getByRole('button', { name: new RegExp(person.name) }).first(),
      ).toBeVisible();
    }
    // The sample family's fourth person is not on this household's board.
    await expect(page.getByText('Wren', { exact: true })).toHaveCount(0);
  });

  test('a school morning shows each seeded person their leave time', async ({ page }) => {
    await page.goto('/today');
    const leave = tile(page, 'Leave times', 'Jo');
    await expect(leave).toBeVisible();
    // Jo's school run is at 8:00 and Alex's stand-up at 9:00.
    await expect(leave.getByText('Alex', { exact: true })).toBeVisible();
    await expect(leaveTime(page, '8:00')).toBeVisible();
    await expect(leaveTime(page, '9:00')).toBeVisible();
    await expect(page.getByText("Tomorrow's plan")).toHaveCount(0);
  });

  // COL-399: at wall and laptop size the leave times ran past their tile ("8:0") and
  // dinner's "Start at 5:30" was cut off at its edge.
  test('the leave times and dinner tonight show whole inside their tiles', async ({ page }) => {
    await page.goto('/today');
    await expect(leaveTime(page, '9:00')).toBeVisible();
    await expect(page.getByText(/Start at 5:30/)).toBeVisible();
    expect(await page.evaluate<string[]>(findCut), 'text cut off at the tile edge').toEqual([]);
  });

  test('in the evening Tomorrow’s plan takes its place', async ({ page }) => {
    await page.goto(`${evening}/today`);
    await expect(page.getByText('Monday, December 14')).toBeVisible();
    const plan = tile(page, "Tomorrow's plan", 'Swim class');
    await expect(plan).toBeVisible();
    await expect(plan.getByText('Eye test', { exact: true })).toBeVisible();
    await expect(page.getByText('Leave times')).toHaveCount(0);
  });

  // The card still draws sample to-dos and goals, and opens the person's list over
  // Today rather than their page at /me/:id; this is what it does today.
  test('tapping a person’s card opens their list', async ({ page }) => {
    await page.goto('/today');
    await page.getByRole('button', { name: "Open Fi's list" }).click();
    await expect(page.getByRole('dialog', { name: 'Everything for Fi today' })).toBeVisible();
  });

  // The seed has a calendar for Fi that a parent has not shown, with an event at 8:00 today and
  // at 8:00 tomorrow. Were it shown, Fi would have a leave time and tomorrow a first item.
  test('an event Calendar hides from the wall does not appear', async ({ page }) => {
    await page.goto('/today');
    await expect(leaveTime(page, '8:00')).toBeVisible();
    // Jo's school run is also at 8:00, so one row there is Jo's and none is Fi's.
    await expect(leaveTime(page, '8:00')).toHaveCount(1);
    await expect(page.getByText('Hidden school trip')).toHaveCount(0);
    await page.goto(`${evening}/today`);
    await expect(tile(page, "Tomorrow's plan", 'Swim class')).toBeVisible();
    await expect(page.getByText('Hidden tomorrow trip')).toHaveCount(0);
    await page.goto('/calendar');
    await expect(page.getByText('Hidden school trip')).toHaveCount(0);
  });
});
