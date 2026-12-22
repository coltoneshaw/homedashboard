import { tileSpan } from './tileSize';
import type { TileSize } from './tileSize';

/**
A window a board fits into: wider than tall, and big enough that a few rows
of tiles can work between the header and the dock. Narrower or shorter, the
tiles stack and the page scrolls. WallScreen.module.css and
TileGrid.module.css say the same in CSS; a test holds the three equal.
*/
export const FIT_QUERY = '(orientation: landscape) and (min-width: 56.25em) and (min-height: 35em)';

/**
How many rows a board's tiles take on a grid this many across, packed the way
the grid packs them (row by row, each tile in the first place it fits, a gap
filled by a later small tile). A tile wider than the grid takes the whole row.
*/
export function packRows(sizes: readonly TileSize[], columns: number): number {
  const across = Math.max(1, Math.floor(columns));
  const taken: boolean[][] = [];
  const isFree = (row: number, col: number, wide: number, tall: number) => {
    for (let r = row; r < row + tall; r++) {
      for (let c = col; c < col + wide; c++) if (taken[r]?.[c] === true) return false;
    }
    return true;
  };
  let rows = 0;
  for (const size of sizes) {
    const span = tileSpan(size);
    const wide = Math.min(span.cols, across);
    const tall = span.rows;
    let isPlaced = false;
    for (let row = 0; !isPlaced; row++) {
      for (let col = 0; !isPlaced && col + wide <= across; col++) {
        if (!isFree(row, col, wide, tall)) continue;
        for (let r = row; r < row + tall; r++) {
          const line = (taken[r] ??= []);
          for (let c = col; c < col + wide; c++) line[c] = true;
        }
        rows = Math.max(rows, row + tall);
        isPlaced = true;
      }
    }
  }
  return rows;
}

/**
Whether one more cell fits in the rows these tiles already take.
*/
export function hasFreeCell(sizes: readonly TileSize[], columns: number): boolean {
  return packRows([...sizes, '1x1'], columns) === packRows(sizes, columns);
}

interface RowRoom {
  /**
  The height the board has between the header and the dock, in px.
  */
  space: number;
  /**
  How many rows its tiles take.
  */
  rows: number;
  /**
  The gap between two rows, in px.
  */
  gap: number;
  /**
  The shortest a row may be and its tiles still work.
  */
  least: number;
  /**
  The tallest a row may grow, so a board of few tiles does not stretch them.
  */
  most: number;
  /**
  How many rows the tallest tile takes. A board that scrolls shows that many
  at once when its rows can be a little under `least` for it, so the tile is
  never cut at rest.
  */
  tallest?: number;
}

/**
How far under the shortest a row may go so the tallest tile shows whole.
*/
const SQUEEZE = 0.8;

/**
How tall a board's rows are in the room it has. Every row fits when each
can be at least `least`: they share the room, up to `most` each. When they
cannot, the board scrolls, and its rows are as tall as lets a whole number
of them fill the room exactly, so wherever it comes to rest no row is cut.
*/
export function fitRows({ space, rows, gap, least, most, tallest = 1 }: RowRoom): {
  height: number;
  scrolls: boolean;
} {
  if (rows <= 0 || space <= 0) return { height: least, scrolls: false };
  const share = (space - (rows - 1) * gap) / rows;
  if (share >= least) {
    return { height: Math.floor(Math.min(share, Math.max(most, least))), scrolls: false };
  }
  let shown = Math.max(1, Math.floor((space + gap) / (least + gap)));
  if (shown < tallest && (space - (tallest - 1) * gap) / tallest >= least * SQUEEZE) {
    shown = tallest;
  }
  return { height: Math.floor((space - (shown - 1) * gap) / shown), scrolls: true };
}

/**
A length from a computed style, as a number of px, or 0.
*/
export function px(value: string): number {
  return Number(value.replace(/px$/, '')) || 0;
}

/**
The shortest a fitted row may be, in units: below it a tile cannot show
what it is for, and the board scrolls instead.
*/
const LEAST_ROW = 0.6;
/**
The tallest a fitted row may grow, in units, and never taller than a cell is wide.
*/
const MOST_ROW = 1.5;

export interface Room {
  space: number;
  columns: number;
  gap: number;
  unit: number;
  cell: number;
}

/**
The height of a fitted board's rows: they share the room when each can be at
least the shortest a row may be, and otherwise a whole number of them fills it.
A board of `fixed` rows keeps them one unit tall unless the room needs them a
little taller to end on a whole row.
*/
export function rowsFor(
  room: Room,
  sizes: readonly TileSize[],
  rows: 'content' | 'fixed' | 'fit',
): { height: number; scrolls: boolean } {
  const isUnit = rows === 'fixed';
  return fitRows({
    space: room.space,
    rows: packRows(sizes, room.columns),
    gap: room.gap,
    least: isUnit ? room.unit : room.unit * LEAST_ROW,
    most: isUnit ? room.unit : Math.min(room.unit * MOST_ROW, Math.max(room.cell, room.unit)),
    tallest: Math.max(1, ...sizes.map((size) => tileSpan(size).rows)),
  });
}

/**
Whether controls this wide fit in a header row this wide beside a lead that
needs `room` and a status this wide, each with a gap between.
*/
export function canToolsFit({
  row,
  room,
  status,
  tools,
  gap,
}: {
  row: number;
  room: number;
  status: number;
  tools: number;
  gap: number;
}): boolean {
  if (tools <= 0) return true;
  return room + (status > 0 ? status + gap : 0) + gap + tools <= row;
}
