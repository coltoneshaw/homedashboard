import { expect, test } from '@playwright/test';
import { measure } from '../scripts/layoutMeasure.mjs';

// The layout check's dock measure on pages drawn here, with no server: a row
// truly under the dock is caught, a row hidden past the end of a list that
// ends above the dock is not, and a list that itself runs under the dock is
// caught with the list scrolled to its end. At 1440x900 the dock is 800 to 880.

const DOCK =
  '<nav aria-label="Screens" style="position:fixed;left:0;right:0;top:800px;height:80px"><a>Today</a></nav>';
const tile = (name: string, style = '') =>
  `<div class="_tile_x" style="height:100px;box-sizing:border-box;${style}"><p>${name}</p></div>`;
// A first tile beside the list, as on the Sunday reset: the list is not under it.
const BESIDE = `<div class="_tile_x" style="position:absolute;left:0;top:100px;width:400px;height:500px"><p>Last week</p></div>`;
const listOf = (bottom: number) => {
  const rows = Array.from({ length: 8 }, (_, n) => tile(`Row ${n + 1}`)).join('');
  return `<div class="_tile_x" style="position:absolute;left:500px;top:100px;width:400px;height:${bottom - 100}px"><div style="height:100%;overflow-y:auto">${rows}</div></div>`;
};

const cases = [
  {
    name: 'a row under the dock',
    body: `<div class="_tile_x" style="position:absolute;left:0;top:740px;width:400px;height:100px"><p>Row 1</p></div>`,
    fault: 'covered by the dock by 40px at the end of the page',
  },
  {
    // Unscrolled, Row 8's box is 800 to 900, across the dock; the list shows it at 500 to 600.
    name: 'a row past the end of a list that ends above the dock',
    body: BESIDE + listOf(600),
    fault: undefined,
  },
  {
    // Scrolled to its end, the list's last row is 750 to 850: 50px under the dock.
    name: 'a list that runs under the dock',
    body: BESIDE + listOf(850),
    fault: 'covered by the dock by 50px at the end of the page',
  },
];

for (const { name, body, fault } of cases) {
  test(`the dock measure: ${name}`, async ({ page }, info) => {
    test.skip(info.project.name !== 'laptop', 'one size is enough');
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.setContent(`<style>body,p{margin:0}</style><body>${body}${DOCK}</body>`);
    const found = await page.evaluate(measure);
    const dock = found.faults.filter((f) => f.fault.startsWith('covered by the dock'));
    expect(dock.map((f) => f.fault)).toEqual(fault === undefined ? [] : [fault]);
  });
}
