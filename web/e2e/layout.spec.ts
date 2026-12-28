import { expect } from '@playwright/test';
import { isAtRest } from '../scripts/layoutMeasure.mjs';
import { faultsOf, isSettledIn, measureTheDay, SIZES } from './layoutGuard';
import { test } from './wall';

// A guard: no page scrolls sideways and no tile runs past its box, at the
// twelve sizes, on the fixed morning (clock.ts MORNING, a Monday). The other
// seeded days are layoutDays.spec.ts.

test('no page scrolls sideways or overflows a tile at the twelve sizes', async ({
  page,
  asParent,
}, info) => {
  // It sets its own sizes, so one project runs it, not three.
  test.skip(info.project.name !== 'wall', 'it sets the sizes itself');
  test.setTimeout(480_000);
  expect(asParent).toBeUndefined();
  const failures = await measureTheDay(page, 'mon');
  expect(failures, failures.join('\n')).toEqual([]);
});

// The same measures with Arrange on and the first tile picked: the corner pill
// sits above the dock inside the window, the picked tile's controls stay in
// its box, and nothing scrolls sideways.
const ARRANGED = ['/today', '/boards/kitchen'];

// Held while arranging only: the page is fine plain. Like HELD, the test fails when one passes.
const HELD_ARRANGED: readonly { path: string; size: string; issue: number }[] = [
  { path: '/today', size: '1024x768', issue: 1617 },
];

test('arranging a board with a tile picked fits at the twelve sizes', async ({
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
      await page.waitForFunction(isAtRest);
      const dock = await page.locator('[data-dock]').boundingBox();
      const box = await pill.boundingBox();
      if (box && dock) {
        if (box.x + box.width > width + 1 || box.x < 0)
          failures.push(`${path} at ${size}: the pill is outside the window`);
        // The bar takes the hidden dock's place, so the board above neither moves nor shrinks.
        if (box.y < dock.y - 1 || box.y + box.height > dock.y + dock.height + 1)
          failures.push(`${path} at ${size}: the bar is not in the dock's place`);
      } else failures.push(`${path} at ${size}: no pill or no dock`);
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

// The guard's own rows: a clipped box counts as told about only by a visible control that names it.
const clipped = (control: string) => `
  <div class="_tile_x" style="width:240px;height:240px;display:flex;flex-direction:column">
    <div id="hours" style="height:60px;overflow:hidden auto"><p style="margin:0;height:50px">Seven</p><p style="margin:0;height:50px">Eight</p><p style="margin:0;height:50px">Nine</p></div>
    ${control}
  </div>`;

for (const row of [
  {
    name: 'a control that names the box',
    control: '<button data-more aria-controls="hours">Later</button>',
    isFault: false,
  },
  {
    name: 'a +N more that names another box',
    control: '<button data-more aria-controls="elsewhere">+2 more</button>',
    isFault: true,
  },
  { name: 'a +N more that names nothing', control: '<div data-more>+2 more</div>', isFault: true },
  { name: 'no control', control: '', isFault: true },
]) {
  test(`the guard on a clipped box with ${row.name}`, async ({ page }, info) => {
    test.skip(info.project.name !== 'wall', 'it sets the sizes itself');
    await page.setContent(clipped(row.control));
    const faults = await faultsOf(page);
    const isHidden = faults.some((f) => f.fault.startsWith('hidden:'));
    expect(isHidden).toBe(row.isFault);
  });
}

// A button under a person's name is a fault when it is taller than its place (over the hours) or
// wider than its column (over the next one).
for (const row of [
  { name: 'a button inside its place', height: 30, width: 60, isFault: false },
  { name: 'a button over the hours', height: 70, width: 60, isFault: true },
  { name: 'a button wider than its column', height: 30, width: 140, isFault: true },
  {
    name: 'a button whose words spill past its column',
    height: 30,
    width: 100,
    label: 'A longer label than it holds',
    isFault: true,
  },
]) {
  test(`the guard on names with ${row.name}`, async ({ page }, info) => {
    test.skip(info.project.name !== 'wall', 'it sets the sizes itself');
    await page.setContent(`
      <div class="_tile_x" style="width:240px;height:240px;display:flex">
        <div data-person="1" style="width:100px">
          <div style="height:40px"><button style="height:${String(row.height)}px;width:${String(row.width)}px;display:block;white-space:nowrap">${row.label ?? '1 more'}</button></div>
          <div style="height:100px">Hours</div>
        </div>
        <div data-person="2" style="width:100px">
          <div style="height:40px"></div>
          <div style="height:100px">Hours</div>
        </div>
      </div>`);
    const faults = await faultsOf(page);
    expect(faults.some((f) => f.fault.startsWith('a button is over the'))).toBe(row.isFault);
  });
}
