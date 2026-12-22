import { expect } from '@playwright/test';
import { test } from './wall';

// On a board of squares a tile may be as wide as the grid is across, not
// only as wide as the phone-and-tablet column count. The widget playground
// is such a board (six across). A tile is made 4 wide in the page and its
// drawn width is compared with the cell.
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
  await page.goto('/design/widgets');
  await page.waitForLoadState('networkidle');
  const m = await page.evaluate<{
    cell: number;
    gap: number;
    columns: number;
  } | null>(measure);
  if (!m) throw new Error('no sized tile on the playground');
  if (info.project.name === 'phone') {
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
});
