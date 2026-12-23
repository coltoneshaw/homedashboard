/// <reference types="node" />
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import {
  FIT_QUERY,
  canToolsFit,
  fitRows,
  growRows,
  hasFreeCell,
  packRows,
  rowsFor,
} from './boardFit';
import type { TileSize } from './tileSize';

// Today as it starts in the afternoon: the day, dinner, the week's dinners,
// jobs up for grabs, four people and the week.
const today: TileSize[] = ['2x3', '2x1', '1x1', '1x1', '1x1', '1x1', '1x1', '1x1', '4x1'];
const meals: TileSize[] = ['6x2', '4x2', '2x2'];

describe('packRows', () => {
  it.each([
    ['Today on the wall', today, 6, 3],
    ['Today on five columns', today, 5, 4],
    ['Today on three columns', today, 3, 6],
    ['Today stacked', today, 1, 11],
    ['Meals on the wall', meals, 6, 4],
    ['Meals on three columns', meals, 3, 6],
    ['a small tile fills the gap a wide one left', ['1x1', '2x1', '1x1'] as TileSize[], 2, 2],
    ['nothing', [] as TileSize[], 6, 0],
  ])('%s takes the rows the grid packs it into', (_name, sizes, columns, rows) => {
    expect(packRows(sizes, columns)).toBe(rows);
  });
});

describe('hasFreeCell', () => {
  it.each([
    ['Today on the wall is full', today, 6, false],
    ['Today on five columns has a cell over', today, 5, true],
    ['nothing has room', [] as TileSize[], 6, false],
    ['one tile leaves room beside it', ['1x1'] as TileSize[], 6, true],
  ])('%s', (_name, sizes, columns, isFree) => {
    expect(hasFreeCell(sizes, columns)).toBe(isFree);
  });
});

describe('fitRows', () => {
  it.each([
    // name, space, rows, gap, least, most, height, scrolls
    ['three rows share the room', 1000, 3, 20, 100, 400, 320, false],
    ['one row stops at the most', 1000, 1, 20, 100, 400, 400, false],
    ['rows exactly at the least still fit', 336, 3, 12, 104, 400, 104, false],
    ['too many rows scroll a whole row at a time', 500, 7, 12, 192, 282, 244, true],
    ['a row is never squeezed under the least', 330, 7, 12, 192, 282, 330, true],
    ['a room for not even one row still shows one', 80, 4, 12, 192, 282, 80, true],
    ['no rows', 800, 0, 12, 192, 282, 192, false],
  ])('%s', (_name, space, rows, gap, least, most, height, scrolls) => {
    const fit = fitRows({ space, rows, gap, least, most });
    expect(fit).toEqual({ height, scrolls });
    if (!fit.scrolls) return;
    // A row that scrolls is never under the least unless the room is.
    expect(fit.height).toBeGreaterThanOrEqual(Math.min(least, space));
    // Wherever it comes to rest, whole rows fill the room to within a row's rounding.
    const shown = Math.round((space + gap) / (fit.height + gap));
    const used = shown * fit.height + (shown - 1) * gap;
    expect(used).toBeLessThanOrEqual(space);
    expect(space - used).toBeLessThan(shown);
  });
});

describe('rowsFor, by window', () => {
  // What a board's room measures at each window: the height between the
  // header and the dock, the columns, the gap, the unit, a cell's width and
  // the shortest row (12.5rem at that window's root size).
  it.each([
    [
      'Today, 2560x1440',
      { space: 1076, columns: 6, gap: 17, unit: 271, cell: 400, least: 288 },
      today,
      'fit',
      347,
      false,
    ],
    [
      'Today, 1920x1080',
      { space: 800, columns: 6, gap: 13, unit: 203, cell: 300, least: 216 },
      today,
      'fit',
      258,
      false,
    ],
    [
      'Today, 1440x900: four rows would be short, three show whole',
      { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 },
      today,
      'fit',
      222,
      true,
    ],
    [
      'Today, 1024x600: one row at a time',
      { space: 376, columns: 3, gap: 12, unit: 188, cell: 320, least: 200 },
      today,
      'fit',
      376,
      true,
    ],
    [
      'Meals, 1280x800: the week and groceries, three rows',
      { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 },
      meals,
      'fit',
      205,
      true,
    ],
    [
      'a board of unit rows that fits',
      { space: 900, columns: 6, gap: 12, unit: 188, cell: 300, least: 200 },
      meals,
      'fixed',
      200,
      false,
    ],
    [
      'a board of unit rows that scrolls',
      { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 },
      [...today, ...today],
      'fixed',
      205,
      true,
    ],
  ] as const)('%s', (_name, room, sizes, rows, height, scrolls) => {
    expect(rowsFor(room, sizes, rows)).toEqual({ height, scrolls });
  });
});

describe('growRows', () => {
  it.each([
    // name, base, need, height, gap, rows
    ['content that fits keeps its size', 1, 180, 200, 12, 1],
    ['a little more takes a second row', 1, 250, 200, 12, 2],
    ['exactly two rows and their gap is two', 1, 412, 200, 12, 2],
    ['never fewer than its size', 2, 100, 200, 12, 2],
    ['a month grid takes three', 2, 600, 233, 12, 3],
    ['no rows yet', 1, 600, 0, 12, 1],
  ])('%s', (_name, base, need, height, gap, rows) => {
    expect(growRows({ base, need, height, gap })).toBe(rows);
  });

  it('a grown tile counts its rows when the board is packed', () => {
    expect(packRows(['4x1', { cols: 2, rows: 3 }, '2x1'], 6)).toBe(3);
  });
});

describe('canToolsFit', () => {
  it.each([
    ['plenty of room', 1400, 200, 160, 400, true],
    ['just enough', 600, 200, 100, 276, true],
    ['one pixel short', 600, 200, 100, 277, false],
    ['a phone', 296, 192, 36, 300, false],
    ['no controls', 100, 200, 0, 0, true],
  ])('%s', (_name, row, room, status, tools, fits) => {
    expect(canToolsFit({ row, room, status, tools, gap: 12 })).toBe(fits);
  });
});

describe('the window a board fits into', () => {
  it.each(['WallScreen.module.css', 'TileGrid.module.css'])(
    '%s fits on the same windows',
    (file) => {
      const css = readFileSync(path.join(process.cwd(), 'src/shared/ds/layout', file), 'utf8');
      expect(css).toContain(`@media ${FIT_QUERY} {`);
    },
  );
});
