/// <reference types="node" />
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import {
  claimRows,
  mostRows,
  packPlaces,
  rowEnds,
  pagedRows,
  rowsShown,
  pagesOf,
  planBoard,
  FIT_QUERY,
  hasHoles,
  fitRows,
  growRows,
  grownRows,
  hasFreeCell,
  packRows,
  restRows,
  rowsFor,
} from './boardFit';
import type { Offer, Shape } from './boardFit';
import { tileSpan } from './tileSize';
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

describe('packPlaces on numbers no board should have', () => {
  // Each once hung the tab: the loop looked for a place it could never find.
  it.each([
    ['a size that is not AxB', ['wide'] as unknown as TileSize[], 6, [{ row: 0, rows: 1, col: 0 }]],
    ['no columns', ['2x1'], 0, [{ row: 0, rows: 1, col: 0 }]],
    [
      'NaN columns',
      ['2x1', '1x1'],
      NaN,
      [
        { row: 0, rows: 1, col: 0 },
        { row: 1, rows: 1, col: 0 },
      ],
    ],
    ['Infinity columns', ['2x1'], Infinity, [{ row: 0, rows: 1, col: 0 }]],
    [
      'a tile wider than the grid',
      ['6x2', '1x1'],
      4,
      [
        { row: 0, rows: 2, col: 0 },
        { row: 2, rows: 1, col: 0 },
      ],
    ],
    ['NaN across', [{ cols: NaN, rows: 2 }], 6, [{ row: 0, rows: 2, col: 0 }]],
    ['NaN down', [{ cols: 2, rows: NaN }], 6, [{ row: 0, rows: 1, col: 0 }]],
    ['no width', [{ cols: 0, rows: 1 }], 6, [{ row: 0, rows: 1, col: 0 }]],
    ['Infinity down', [{ cols: 1, rows: Infinity }], 6, [{ row: 0, rows: 1, col: 0 }]],
  ] as const)('%s still packs', (_name, sizes, columns, places) => {
    expect(packPlaces(sizes, columns)).toEqual(places);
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
      'Today, 1440x900: four rows would be a fifth short, three show whole',
      { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 },
      today,
      'fit',
      222,
      true,
    ],
    [
      'Money, 1200x900: four rows would be a seventh short, so three show and it scrolls',
      { space: 740, columns: 4, gap: 16, unit: 188, cell: 280, least: 200 },
      ['1x1', '1x1', '2x1', '2x1', '2x1', '2x1', '2x1', '2x1'] as const,
      'fit',
      236,
      true,
    ],
    [
      'Chores at the wall, 2560x1440: four rows 1px short of the floor all show',
      { space: 1199, columns: 6, gap: 16, unit: 270, cell: 400, least: 288 },
      ['2x1', '2x1', '2x1', '2x1', '2x1', '2x1', '1x1', '1x1', '2x2'] as const,
      'fit',
      287,
      false,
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
      'Meals, 1280x800: two-row tiles, so two rows show whole, not three with one cut',
      { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 },
      meals,
      'fit',
      314,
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
    expect(rowsFor(room, sizes, rows)).toMatchObject({ height, scrolls });
  });
});

// A growing tile's rows are added at the height the tiles' own sizes give
// (rowsFor's keep). Meals at 1920x1080: the week 6x1, groceries 4x2 and stock
// 2x2 fill three rows of 285. Grown to two rows the board would choose four
// rows a page at about 210, where the cards need three, and settle there.
describe('rows a growing tile takes', () => {
  const room = { space: 881, columns: 6, gap: 13, unit: 203, cell: 300, least: 216 };
  const own: TileSize[] = ['6x1', '4x2', '2x2'];
  const grownToTwo = [{ cols: 6, rows: 2 }, ...own.slice(1)];
  const height = rowsFor(room, own, 'fit').height;

  it('never squeeze the rows under the shortest', () => {
    expect(height).toBe(285);
    expect(rowsFor(room, grownToTwo, 'fit').height).toBeLessThan(room.least);
    expect(grownRows(room, own, grownToTwo, 'fit')).toMatchObject({ height, scrolls: true });
  });

  it('share the room where the whole board fits at rows no shorter than the shortest', () => {
    // The Meals default at 1920x1080: the week grown to two rows, its lists in one row under it.
    const wall = { space: 846, columns: 6, gap: 16, unit: 203, cell: 300, least: 216 };
    const lists: TileSize[] = ['6x1', '4x1', '2x1'];
    const grown = [{ cols: 6, rows: 2 }, ...lists.slice(1)];
    expect(grownRows(wall, lists, grown, 'fit')).toMatchObject({ height: 271, scrolls: false });
  });

  // Two rows of 271 and a gap hold 558 px: a week that needs more would grow
  // again at the shared height and never come back, so the rows keep the
  // height the tiles' own sizes give (300 in this room).
  it.each([
    { need: 540, height: 271 },
    { need: 558, height: 271 },
    { need: 560, height: 300 },
    { need: 586, height: 300 },
  ])(
    'share the room only where a grown tile that needs $need px still fits',
    ({ need, height }) => {
      const wall = { space: 846, columns: 6, gap: 16, unit: 203, cell: 300, least: 216 };
      const lists: TileSize[] = ['6x1', '4x1', '2x1'];
      const grown = [{ cols: 6, rows: 2 }, ...lists.slice(1)];
      const canHold = (each: number) => 2 * each + wall.gap >= need;
      expect(grownRows(wall, lists, grown, 'fit', canHold).height).toBe(height);
    },
  );

  it.each([
    { name: 'the week at one row', need: 281, rows: 1 },
    { name: 'the week needing 473 px', need: 473, rows: 2 },
    { name: 'the week needing 579 px', need: 579, rows: 2 },
    { name: 'the week needing 600 px', need: 600, rows: 3 },
  ])('$name takes $rows', ({ need, rows }) => {
    expect(growRows({ base: 1, need, height, gap: room.gap })).toBe(rows);
  });
});

describe('restRows', () => {
  const tall = { row: 0, rows: 3 };
  it.each([
    // name, places, rows, shown, rests, end
    [
      'one-row tiles rest on every row',
      [0, 1, 2, 3].map((row) => ({ row, rows: 1 })),
      4,
      2,
      [0, 1, 2, 3],
      5,
    ],
    [
      'a three-row tile: rest above it and below it, room left at the end',
      [tall, { row: 3, rows: 1 }],
      4,
      3,
      [0, 3],
      6,
    ],
    [
      'two-row tiles rest every two rows',
      [0, 2, 4].map((row) => ({ row, rows: 2 })),
      6,
      2,
      [0, 2, 4],
      6,
    ],
  ])('%s', (_name, places, rows, shown, rests, end) => {
    expect(restRows(places, rows, shown)).toEqual({ rests, end });
  });

  it.each([
    ['a tile taller than what shows is never whole', [tall], 3, 2],
    [
      'two-row tiles cannot rest whole three rows at a time',
      [0, 2, 4].map((row) => ({ row, rows: 2 })),
      6,
      3,
    ],
  ])('%s', (_name, places, rows, shown) => {
    expect(restRows(places, rows, shown)).toBeUndefined();
  });

  it('tall tiles out of step: it rests on the top of each, so each shows whole', () => {
    // Calendar at 1280x800: This month grown to three rows, a small tile, and
    // another three-row tile beside them a row lower.
    const fit = rowsFor(
      { space: 624, columns: 4, gap: 12, unit: 188, cell: 280, least: 200 },
      [{ cols: 2, rows: 3 }, '2x1', { cols: 2, rows: 3 }],
      'fit',
    );
    expect(fit).toEqual({ height: 200, scrolls: true, rests: [0, 1], end: 4 });
  });

  it('Today in a short room rests on whole rows only', () => {
    const fit = rowsFor(
      { space: 600, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 },
      today,
      'fit',
    );
    expect(fit).toEqual({ height: 192, scrolls: true, rests: [0, 3], end: 6 });
  });
});

describe('hasHoles', () => {
  it.each([
    // name, sizes, columns, holes
    ['Calendar on five: the week drops under the day', ['2x3', '4x1', '4x2'], 5, true],
    [
      'Calendar on six: the week beside the day, the month under it',
      ['2x3', '4x1', '4x2'],
      6,
      false,
    ],
    ['a short last row is not a hole', ['2x1', '2x1', '1x1'], 4, false],
    ['small tiles fill a row', ['1x1', '1x1', '1x1', '1x1', '1x1'], 4, false],
    ['one column never has holes', ['2x3', '4x1'], 1, false],
  ] as const)('%s', (_name, sizes, columns, holes) => {
    expect(hasHoles(sizes, columns)).toBe(holes);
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

describe('the window a board fits into', () => {
  it.each(['WallScreen.module.css', 'TileGrid.module.css'])(
    '%s fits on the same windows',
    (file) => {
      const css = readFileSync(path.join(process.cwd(), 'src/shared/ds/layout', file), 'utf8');
      expect(css).toContain(`@media ${FIT_QUERY} {`);
    },
  );
});

/**
One-row tiles, one a row.
*/
function rowsOf(count: number) {
  return Array.from({ length: count }, (_, row) => ({ row, rows: 1 }));
}

describe('the pages of a board that does not fit', () => {
  const room = { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 };
  it.each([
    {
      name: 'one row more than shows: two pages',
      rests: [0, 1, 2, 3],
      places: rowsOf(4),
      pages: [0, 3],
    },
    {
      name: 'nine rows, three show: three pages',
      rests: [0, 1, 2, 3, 4, 5, 6, 7, 8],
      places: rowsOf(9),
      pages: [0, 3, 6],
    },
    // A tile on rows 2 and 3 would be cut by a page that starts at row 3: page 2 starts at row 2.
    {
      name: 'a tall tile across the fold: page 2 starts with it',
      rests: [0, 1, 2, 4],
      places: [
        { row: 0, rows: 1 },
        { row: 1, rows: 1 },
        { row: 2, rows: 2 },
        { row: 4, rows: 1 },
      ],
      pages: [0, 2],
    },
    // Rests on every row but a tile cut at row 1: page 2 may not jump to row 3.
    {
      name: 'never past the top of a tile not yet whole',
      rests: [0, 1, 2, 3],
      places: [
        { row: 0, rows: 1 },
        { row: 1, rows: 3 },
        { row: 3, rows: 1 },
      ],
      pages: [0, 1],
    },
    { name: 'everything shows: one page', rests: [0], places: rowsOf(3), pages: [0] },
  ])('$name', ({ rests, places, pages }) => {
    expect(pagesOf(rests, 205, room, places)).toEqual(pages);
  });
});

describe('the most rows a room shows', () => {
  const at = { columns: 4, gap: 12, unit: 188, cell: 300, least: 200 };
  // Rows may go a fifth under the floor (160px here) before one fewer shows.
  it.each([
    { name: '1280x800: three rows of 160 and their gaps fit 640', space: 640, rows: 3 },
    { name: 'four just fit at a fifth under', space: 4 * 160 + 3 * 12, rows: 4 },
    { name: 'a pixel short of four is three', space: 4 * 160 + 3 * 12 - 1, rows: 3 },
    { name: 'a room for less than one row still shows one', space: 100, rows: 1 },
  ])('$name', ({ space, rows }) => {
    expect(mostRows({ ...at, space })).toBe(rows);
  });
});

// A parent may arrange a board in any order. Whatever the order, every tile
// is whole on some page: no page start ever leaves a tile cut on all of them.
describe('every tile is whole on some page, in any arrangement', () => {
  const rooms = {
    '1280x800': { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 },
    '1024x768': { space: 592, columns: 4, gap: 12, unit: 188, cell: 230, least: 200 },
    '1440x900': { space: 740, columns: 4, gap: 12, unit: 188, cell: 330, least: 200 },
  };
  const arrangements: { name: string; sizes: TileSize[] }[] = [
    {
      name: 'a tall tile placed after a gap (Money, savings before spending)',
      sizes: ['1x1', '1x1', '2x1', '2x2', '2x1', '2x2', '2x1', '1x1'],
    },
    { name: 'tall tiles out of step', sizes: ['2x2', '2x1', '2x2', '2x1', '2x2'] },
    {
      name: 'a three-row tile after a row of small ones',
      sizes: ['1x1', '1x1', '1x1', '1x1', '2x3', '2x2'],
    },
    {
      name: 'a tile whose row is far below the first page',
      sizes: [...Array.from({ length: 10 }, (): TileSize => '2x1'), '2x3'],
    },
    { name: 'a whole-row tile under tall ones', sizes: ['2x2', '2x2', '4x1', '2x2', '1x1'] },
  ];
  const cases = arrangements.flatMap((arrangement) =>
    Object.entries(rooms).map(([size, room]) => ({ ...arrangement, size, room })),
  );
  it.each(cases)('$name at $size', ({ sizes, room }) => {
    const most = mostRows(room);
    const shapes = sizes.map((size) => {
      const [cols = 1, rows = 1] = size.split('x').map(Number);
      return { cols, rows: Math.min(rows, most) };
    });
    const fit = rowsFor(room, shapes, 'fit');
    const shown = fit.scrolls ? rowsShown(fit.height, room) : packRows(shapes, room.columns);
    const pages = fit.scrolls
      ? pagesOf(fit.rests, fit.height, room, packPlaces(shapes, room.columns))
      : [0];
    const cut = packPlaces(shapes, room.columns).filter((place) =>
      pages.every((start) => !(start <= place.row && place.row + place.rows <= start + shown)),
    );
    expect(cut).toEqual([]);
  });
});

describe('claimRows', () => {
  // One column, two rows to a page.
  const column = { space: 400, columns: 1, gap: 12, unit: 188, cell: 300, least: 190 };
  // House as it ships: Lights, Speakers, Around, Scenes, Cameras.
  const house = ['2x2', '2x2', '2x3', '2x1', '1x1'] as const;
  const wall = { space: 1076, columns: 6, gap: 17, unit: 271, cell: 400, least: 288 };
  const tablet = { space: 608, columns: 4, gap: 12, unit: 188, cell: 226, least: 200 };
  it.each([
    {
      why: 'a board on one page with no free cell keeps every tile as it was',
      room: wall,
      wants: { 0: 3, 1: 3, 2: 3, 3: 3, 4: 3 },
      most: 3,
      claims: {},
    },
    {
      why: "a board of pages keeps its tiles: the row under Lights is Around's, on the next page",
      room: tablet,
      wants: { 0: 3 },
      most: 3,
      claims: {},
    },
    {
      why: 'a tile that wants nothing takes nothing',
      room: tablet,
      wants: {},
      most: 3,
      claims: {},
    },
  ])('$why', ({ room, wants, most, claims }) => {
    expect(claimRows({ room, shapes: house, wants, rows: 'fit', most })).toEqual(claims);
  });

  it.each([
    {
      why: 'two tiles over free cells each take only the cells under them',
      // Three columns: a 1x3, then two 1x1s beside it. Each 1x1 has two free
      // cells under it. No tile moves for another, so no cell is under two
      // tiles and no two claims ever want the same one.
      shapes: ['1x3', '1x1', '1x1'] as const,
      room: { space: 900, columns: 3, gap: 12, unit: 188, cell: 300, least: 200 },
      wants: { 2: 2, 1: 2 },
      claims: { 1: 2, 2: 2 },
    },
    {
      why: 'a claim that would add a page is refused',
      // One column, two rows to a page: four tiles fill two pages, and a row
      // more for any is a third.
      shapes: ['1x1', '1x1', '1x1', '1x1'] as const,
      room: column,
      wants: { 0: 1 },
      claims: {},
    },
    {
      why: 'never past the rows a page shows, free cell or not',
      shapes: ['1x3', '1x1', '1x1'] as const,
      room: { space: 900, columns: 2, gap: 12, unit: 188, cell: 300, least: 200 },
      wants: { 2: 1 },
      most: 1,
      claims: {},
    },
    {
      why: 'a tile takes the free cell under it',
      shapes: ['1x3', '1x1', '1x1'] as const,
      room: { space: 900, columns: 2, gap: 12, unit: 188, cell: 300, least: 200 },
      wants: { 2: 1 },
      claims: { 2: 1 },
    },
    {
      why: "on one page no tile moves for another: the cell under the second is not the first one's",
      shapes: ['1x3', '1x1', '1x1'] as const,
      room: { space: 900, columns: 2, gap: 12, unit: 188, cell: 300, least: 200 },
      wants: { 1: 1 },
      claims: {},
    },
  ])('$why', ({ shapes, room, wants, most = 3, claims }) => {
    expect(claimRows({ room, shapes, wants, rows: 'fit', most })).toEqual(claims);
  });

  // Today with a family of four at 1440x900, the laptop's window: five
  // columns, two pages starting at rows 1 and 4. The person card in the last
  // column (place 6) has a free cell under it, and taking it moves no tile,
  // but page 2 would start a row later and every row would be shorter: refused.
  it('Today at 1440x900 keeps its page starts: a claim that moves one is refused', () => {
    const room = { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 };
    const family: TileSize[] = [
      '2x3',
      '2x1',
      '2x1',
      '2x1',
      ...Array.from({ length: 6 }, (): TileSize => '1x1'),
      '4x1',
    ];
    expect(claimRows({ room, shapes: family, wants: { 6: 1 }, rows: 'fit', most: 3 })).toEqual({});
  });

  // Today as it ships, every tile asking for rows: the board packs as before,
  // each tile where it was and every row as tall (the layout guard's /today).
  it.each([
    ['2560x1440', { space: 1076, columns: 6, gap: 17, unit: 271, cell: 400, least: 288 }],
    ['1920x1080', { space: 800, columns: 6, gap: 13, unit: 203, cell: 300, least: 216 }],
    ['1440x900', { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 }],
  ])('Today at %s packs as before', (_, room) => {
    const wants = Object.fromEntries(today.map((__, at) => [at, 3]));
    const claims = claimRows({ room, shapes: today, wants, rows: 'fit', most: 3 });
    const claimed = today.map((size, at) => {
      const span = tileSpan(size);
      return { cols: span.cols, rows: span.rows + (claims[at] ?? 0) };
    });
    const before = packPlaces(today, room.columns);
    const after = packPlaces(claimed, room.columns);
    for (const [at, place] of after.entries()) {
      if (claims[at] === undefined) expect(place).toEqual(before[at]);
    }
    expect(rowsFor(room, claimed, 'fit').height).toBe(rowsFor(room, today, 'fit').height);
  });

  it('takes no more rows than it asks for', () => {
    const room = { space: 900, columns: 2, gap: 12, unit: 188, cell: 300, least: 200 };
    expect(
      claimRows({ room, shapes: ['1x3', '1x1'], wants: { 1: 1 }, rows: 'fit', most: 3 }),
    ).toEqual({ 1: 1 });
  });

  it('takes a free cell on a one-page board without adding a row', () => {
    // Two columns: a 1x2 beside a 1x1 leaves the cell under the 1x1 free.
    const room = { space: 900, columns: 2, gap: 12, unit: 188, cell: 300, least: 200 };
    expect(
      claimRows({ room, shapes: ['1x2', '1x1'], wants: { 1: 1 }, rows: 'fit', most: 3 }),
    ).toEqual({
      1: 1,
    });
  });
});

describe('planBoard', () => {
  const rooms = {
    wall: { space: 1076, columns: 6, gap: 17, unit: 271, cell: 400, least: 288 },
    desktop: { space: 800, columns: 6, gap: 13, unit: 203, cell: 300, least: 216 },
    laptop: { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 },
    small: { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 },
    tablet: { space: 608, columns: 4, gap: 12, unit: 188, cell: 226, least: 200 },
  };
  // House as it starts: Lights, Speakers, Around, Scenes, Cameras.
  const house: TileSize[] = ['2x2', '2x2', '2x3', '2x1', '1x1'];
  const houseOffers = [
    { sizes: ['2x2', '2x1', '1x2', '3x2'] as TileSize[] },
    { sizes: ['2x2', '2x1', '1x2'] as TileSize[] },
    { sizes: ['2x3', '2x2', '1x3', '1x2', '2x1'] as TileSize[] },
    { sizes: ['2x1', '1x1', '1x2', '2x2'] as TileSize[], lastSizes: ['1x1'] as TileSize[] },
    { sizes: ['1x1', '2x1', '2x2'] as TileSize[] },
  ];
  const drawn = (plan: { order: number[]; sizes: TileSize[] }) =>
    plan.order.map((at) => plan.sizes[at]).join(' ');

  // Calendar at 1067x600: the day, the week and the month, two rows a page.
  const calendarRoom = { space: 439, columns: 6, gap: 12, unit: 188, cell: 154, least: 200 };
  const calendar: TileSize[] = ['2x3', '4x1', '4x2'];
  const calendarOffers = [
    { sizes: ['2x3', '2x2', '1x3', '3x3'] as TileSize[] },
    { sizes: ['4x1', '3x1', '6x1', '2x1'] as TileSize[] },
    { sizes: ['4x2', '3x2', '6x2', '4x3'] as TileSize[] },
  ];

  it('never draws a tile across a page end', () => {
    const plan = planBoard({
      room: calendarRoom,
      sizes: calendar,
      offers: calendarOffers,
      rows: 'fit',
    });
    const shapes = plan.order.map((at) => plan.sizes[at] ?? '1x1');
    const { fitted, places } = pagedRows(calendarRoom, shapes, 'fit');
    const shown = rowsShown(fitted.height, calendarRoom);
    expect(shown).toBe(2);
    // The day steps down to a page's two rows; the month starts page 2.
    expect(drawn(plan)).toBe('2x2 4x1 6x2');
    for (const place of places) {
      expect(Math.floor(place.row / shown)).toBe(Math.floor((place.row + place.rows - 1) / shown));
    }
  });

  it.each([
    // Around would cross the page's end: it steps down to the one row left
    // under Lights, beside Scenes. Scenes keeps its 1x1 for when nothing else
    // fits, so Cameras is alone on page 2, at its largest size.
    ['small', '2x2 2x2 2x1 2x1 2x2'],
    // Two rows a page: Lights and Speakers, then Around, Scenes and Cameras.
    ['tablet', '2x2 2x2 2x1 2x1 1x1'],
    // Around fits down the last column at 1x3, and the board is one page.
    ['laptop', '2x2 2x2 1x3 2x1 1x1'],
    // One page as it is: drawn as it is.
    ['desktop', '2x2 2x2 2x3 2x1 1x1'],
    ['wall', '2x2 2x2 2x3 2x1 1x1'],
  ] as const)('House at %s', (room, sizes) => {
    expect(
      drawn(planBoard({ room: rooms[room], sizes: house, offers: houseOffers, rows: 'fit' })),
    ).toBe(sizes);
  });

  // 1440x900 as drawn: the grid takes a sixth column (hasHoles), and House is
  // one page as it is. Cameras stays at its own size there: a card too tall
  // for a one-row tile is the card's to fix, not a reason for a second page.
  it('House at 1440x900, six columns, is one page as it is', () => {
    const room = { ...rooms.laptop, columns: 6, cell: 220 };
    const plan = planBoard({ room, sizes: house, offers: houseOffers, rows: 'fit' });
    expect(drawn(plan)).toBe(house.join(' '));
    expect(rowsFor(room, house, 'fit').scrolls).toBe(false);
  });

  it('a tile on the page before steps down to make room for the only tile on the last', () => {
    const offers = houseOffers.map(({ sizes }) => ({ sizes }));
    expect(drawn(planBoard({ room: rooms.small, sizes: house, offers, rows: 'fit' }))).toBe(
      '2x2 2x2 2x1 1x1 1x1',
    );
  });

  it('a later tile that fits whole goes before one that would cross the page end', () => {
    // Four columns, three rows a page: the 2x3 cannot step down, the 1x1 after it fills the row.
    const sizes: TileSize[] = ['2x2', '2x2', '2x3', '1x1', '1x1'];
    const offers = sizes.map((size) => ({ sizes: [size] }));
    expect(drawn(planBoard({ room: rooms.small, sizes, offers, rows: 'fit' }))).toBe(
      '2x2 2x2 1x1 1x1 2x3',
    );
  });

  // A tile whose list shows nothing at its size has a floor: the rows it needs
  // for its first thing. On a board that fits one page it takes the smallest
  // size it offers that reaches it, where the board keeps its pages.
  it.each([
    {
      name: 'reached by a taller size it offers',
      floor: 2,
      offer: ['1x1', '2x1', '1x2'],
      at: '1x2',
    },
    { name: 'no taller size offered', floor: 2, offer: ['1x1', '2x1'], at: '1x1' },
    {
      name: 'the taller size is a last size',
      floor: 2,
      offer: ['1x1', '1x2'],
      last: ['1x2'],
      at: '1x1',
    },
    { name: 'met already', floor: 1, offer: ['1x1', '1x2'], at: '1x1' },
    { name: 'only a size that adds a page', floor: 3, offer: ['1x1', '1x3'], at: '1x1' },
  ])('a floor: $name', ({ floor, offer, last, at }) => {
    // Three rows at five columns, one page; a 1x3 second tile makes it four, two pages.
    const sizes: TileSize[] = ['2x2', '1x1', '1x1', '2x1', '6x1'];
    const offers: Offer[] = [
      { sizes: ['2x2'] },
      { sizes: offer as TileSize[], ...(last && { lastSizes: last as TileSize[] }) },
      { sizes: ['1x1'] },
      { sizes: ['2x1'] },
      { sizes: ['6x1'] },
    ];
    const plan = planBoard({
      room: rooms.laptop,
      sizes,
      offers,
      rows: 'fit',
      floors: { 1: floor },
    });
    expect(plan.sizes[1]).toBe(at);
    expect(plan.sizes.filter((_, each) => each !== 1)).toEqual(['2x2', '1x1', '2x1', '6x1']);
  });

  // With no size that keeps the pages, a floor moves its tile and the tiles
  // after it on, whole, rather than leave a blank tile with a count: never a
  // tile before it, and never into a page of a single tile.
  it('a floor moves its tile and the tiles after it to a later page', () => {
    // At 1280x800 the first tile at 2x2 pushes three tiles a page later.
    const room = { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 };
    const sizes: TileSize[] = ['2x1', '3x1', '2x1', '1x1', '2x1', '4x2', '4x1', '1x2'];
    const offers: Offer[] = sizes.map((size, at) => ({
      sizes: at === 0 ? ['2x1', '2x2'] : [size],
    }));
    const plan = planBoard({ room, sizes, offers, rows: 'fit', floors: { 0: 2 } });
    expect(plan.sizes[0]).toBe('2x2');
  });

  // The boards fe-calendar found showing a count alone, measured on main.
  it.each([
    {
      name: "Fi's jobs at 1280x800 keeps the 2x2 it is placed at",
      room: { natural: 4, space: 604, columns: 4, gap: 12, unit: 188, cell: 290, least: 200 },
      sizes: ['2x1', '2x2', '2x2', '2x2', '2x2', '2x1'],
      offers: [
        ['2x1', '1x1', '2x2'],
        ['2x1', '2x2', '1x2', '1x1'],
        ['1x1', '2x1', '2x2'],
        ['2x1', '1x1', '2x2'],
        ['2x2', '2x3', '1x2', '1x3', '2x1'],
        ['1x1', '2x1'],
      ],
      floors: { 2: 2 },
      at: 2,
      want: '2x2',
    },
    {
      name: "Up for grabs at 1024x768, in the page's last row, moves on at 1x2",
      room: { natural: 3, space: 544, columns: 4, gap: 12, unit: 188, cell: 226, least: 200 },
      sizes: ['2x3', '2x1', '2x1', '1x1', '1x1', '1x1', '1x1', '1x1', '1x1', '4x1'],
      offers: [
        ['2x3', '2x2', '1x3', '3x3'],
        ['2x2', '2x1', '2x3'],
        ['2x1', '1x1', '2x2'],
        ...Array.from({ length: 6 }, () => ['1x1', '1x2', '2x1']),
        ['4x1', '3x1', '6x1', '2x1'],
      ],
      floors: { 0: 3, 4: 2 },
      at: 4,
      want: '1x2',
    },
  ])('a floor: $name', ({ room, sizes, offers, floors, at, want }) => {
    const plan = planBoard({
      room,
      sizes: sizes as TileSize[],
      offers: offers.map((each) => ({ sizes: each as TileSize[] })),
      rows: 'fit',
      floors,
    });
    expect(plan.sizes[at]).toBe(want);
  });

  it('a tile that would cross the page end never takes a larger size', () => {
    // On the wall the 1x3 would cross the page end; it offers 6x1, which fits
    // the row left but is larger than its own size: it is not taken.
    const sizes: TileSize[] = ['4x2', '2x2', '1x3', '2x2', '3x1', '2x2', '4x1'];
    const offers: Offer[] = [
      { sizes: ['4x2', '4x1'] },
      { sizes: ['2x2', '3x2'] },
      { sizes: ['1x3', '6x1'] },
      { sizes: ['2x2'] },
      { sizes: ['3x1', '1x3'] },
      { sizes: ['2x2', '4x2'] },
      { sizes: ['4x1', '2x3'] },
    ];
    const plan = planBoard({ room: rooms.wall, sizes, offers, rows: 'fit' });
    expect(plan.sizes[2]).toBe('1x3');
  });

  it('a lone tile on the last page never grows into a size a parent keeps', () => {
    const offers = houseOffers.map((offer, at): Offer =>
      at === 4 ? { sizes: ['1x1', '2x1', '2x2'], lastSizes: ['2x2'] } : offer,
    );
    expect(drawn(planBoard({ room: rooms.small, sizes: house, offers, rows: 'fit' }))).toBe(
      '2x2 2x2 2x1 2x1 2x1',
    );
  });

  it('a lone tile on the last page that offers one size stays as it is', () => {
    const offers = houseOffers.map((offer, at): Offer => (at === 4 ? { sizes: ['1x1'] } : offer));
    expect(drawn(planBoard({ room: rooms.small, sizes: house, offers, rows: 'fit' }))).toBe(
      '2x2 2x2 2x1 2x1 1x1',
    );
  });

  // The numbers packPlaces is held to (no board should have them): the plan
  // never hangs and draws every tile once.
  it.each([
    ['a size that is not AxB', ['wide', '2x3', '2x3'] as unknown as TileSize[], rooms.small],
    ['no columns', house, { ...rooms.small, columns: 0 }],
    ['NaN columns', house, { ...rooms.small, columns: NaN }],
    ['Infinity columns', house, { ...rooms.small, columns: Infinity }],
    ['no room', house, { ...rooms.small, space: 0 }],
    ['NaN room', house, { ...rooms.small, space: NaN, least: NaN }],
  ] as const)('on %s it still plans', (_name, sizes, room) => {
    const offers = sizes.map((size) => ({ sizes: [size, '1x1'] as TileSize[] }));
    const plan = planBoard({ room, sizes, offers, rows: 'fit' });
    expect(plan.order.toSorted((a, b) => a - b)).toEqual(sizes.map((_, at) => at));
    expect(plan.sizes).toHaveLength(sizes.length);
  });

  it('a board drawn while rows follow their content is drawn as it is', () => {
    expect(
      drawn(planBoard({ room: rooms.small, sizes: house, offers: houseOffers, rows: 'fixed' })),
    ).toBe(house.join(' '));
  });
});

describe('packPlaces in pages', () => {
  it.each([
    // The month would take the row under the week, across the page's end.
    { sizes: ['2x2', '4x1', '4x2'], stride: 2, rows: [0, 0, 2] },
    { sizes: ['2x2', '4x1', '4x2'], stride: 0, rows: [0, 0, 1] },
    // A one-row tile still fills the row left on the page.
    { sizes: ['2x2', '4x1', '4x1'], stride: 2, rows: [0, 0, 1] },
    // A tile below every taken row still starts a page, never on another tile.
    { sizes: ['6x2', '6x2', '2x2'], stride: 3, rows: [0, 3, 6] },
    // A tile taller than a page goes where it fits.
    { sizes: ['6x1', '2x3'], stride: 2, rows: [0, 1] },
  ] as { sizes: TileSize[]; stride: number; rows: number[] }[])(
    '$sizes at $stride rows a page',
    ({ sizes, stride, rows }) => {
      expect(packPlaces(sizes, 6, stride).map((place) => place.row)).toEqual(rows);
    },
  );
});

// Shapes as cells, one that begins a row and one that does not.
const start = (cols: number, rows: number): Shape => ({ cols, rows, isRowStart: true });
const tile = (cols: number, rows: number): Shape => ({ cols, rows });

describe('packPlaces with row starts', () => {
  it.each([
    // The 1x1 would fill the room right of the 2x2; begun on its own row, it goes under.
    { name: 'starts under the tiles before', shapes: [tile(2, 2), start(1, 1)], rows: [0, 2] },
    // Nothing after a row start goes up into the room left before it.
    {
      name: 'keeps later tiles under it',
      shapes: [tile(2, 1), start(4, 1), tile(1, 1)],
      rows: [0, 1, 1],
    },
    // On the first tile it means nothing.
    { name: 'means nothing first', shapes: [start(2, 1), tile(2, 1)], rows: [0, 0] },
    // Under a tall tile, it starts where that tile ends.
    {
      name: 'starts under a tall one',
      shapes: [tile(2, 3), tile(2, 1), start(1, 1)],
      rows: [0, 0, 3],
    },
  ])('$name', ({ shapes, rows }) => {
    expect(packPlaces(shapes, 6).map((place) => place.row)).toEqual(rows);
  });

  it('still keeps a page whole', () => {
    // Pages of two rows: the 2x2 after the break would cross into the second page.
    expect(packPlaces([tile(6, 1), start(2, 2)], 6, 2).map((place) => place.row)).toEqual([0, 2]);
  });
});

describe('rowEnds', () => {
  it.each([
    {
      name: 'the room right of the last tile',
      shapes: [tile(2, 1), start(1, 1)],
      ends: [{ row: 0, rows: 1, col: 2, cols: 4 }],
    },
    {
      name: 'as high as it is free',
      shapes: [tile(2, 2), tile(2, 1), start(1, 1)],
      ends: [{ row: 1, rows: 1, col: 2, cols: 4 }],
    },
    {
      name: 'up past a short tile beside a tall one',
      shapes: [tile(4, 2), start(1, 1)],
      ends: [{ row: 0, rows: 2, col: 4, cols: 2 }],
    },
    { name: 'nothing for a full row', shapes: [tile(6, 1), start(1, 1)], ends: [] },
    { name: 'nothing without a start', shapes: [tile(2, 1), tile(1, 1)], ends: [] },
    {
      name: 'never into the stretch before',
      shapes: [tile(1, 1), start(2, 1), start(1, 1)],
      ends: [
        { row: 0, rows: 1, col: 1, cols: 5 },
        { row: 1, rows: 1, col: 2, cols: 4 },
      ],
    },
  ])('$name', ({ shapes, ends }) => {
    expect(rowEnds(shapes, packPlaces(shapes, 6), 6)).toEqual(ends);
  });
});
