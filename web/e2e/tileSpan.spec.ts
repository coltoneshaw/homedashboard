import { expect, type Page } from '@playwright/test';
import { test } from './wall';

// On a board of squares a tile may be as wide as the grid is across, not
// only as wide as the phone-and-tablet column count. The Today board is
// arranged here as such a board (six across), with one dinner tile on it. The
// tile is made 4 wide in the page and its drawn width is compared with the cell.
const measure = `(() => {
  const tile = document.querySelector('[data-sized]');
  const grid = tile && tile.parentElement;
  if (!tile || !grid) return null;
  tile.style.setProperty('--tile-cols', '4');
  tile.style.setProperty('--tile-rows', '1');
  const style = getComputedStyle(grid);
  const cell = parseFloat(style.gridTemplateColumns.split(' ')[0]);
  const gap = parseFloat(style.columnGap);
  const columns = style.gridTemplateColumns.split(' ').length;
  return { cell, gap, columns };
})()`;

test('a wide tile on a grid of squares spans its full width, and stacks on a phone', async ({
  page,
  asParent,
}, info) => {
  expect(asParent).toBeUndefined();
  const saved = await page.request.put('/api/v1/boards/today', {
    data: {
      items: [{ id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' }],
      grid: { across: 6, down: 3 },
    },
  });
  expect(saved.ok(), await saved.text()).toBe(true);
  try {
    await measureSpan(page, info.project.name);
  } finally {
    await page.request.delete('/api/v1/boards/today');
  }
});

async function measureSpan(page: Page, project: string) {
  await page.goto('/today');
  await page.waitForLoadState('networkidle');
  await page.locator('[data-sized]').first().waitFor({ timeout: 10_000 });
  const m = await page.evaluate<{
    cell: number;
    gap: number;
    columns: number;
  } | null>(measure);
  if (!m) throw new Error('no sized tile on the Today board');
  if (project === 'phone') {
    expect(m.columns).toBe(1);
    return;
  }
  // The tile is zoomed, so compare against the grid's own columns, not pixels.
  expect(m.columns).toBeGreaterThanOrEqual(4);
  const tile = page.locator('[data-sized]').first();
  const box = await tile.boundingBox();
  const tileWidth = box?.width ?? 0;
  // Four cells wide; two cells wide would be about half of this.
  expect(tileWidth).toBeGreaterThan(3 * m.cell + 2 * m.gap);
}
