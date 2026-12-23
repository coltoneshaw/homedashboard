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
A tile's shape on the grid: its size, or cells across and down where a
fitted board gave a growing tile more rows than its size.
*/
export type Shape = TileSize | { cols: number; rows: number };

const spanOf = (shape: Shape) => (typeof shape === 'string' ? tileSpan(shape) : shape);

/**
How many rows a board's tiles take on a grid this many across, packed the way
the grid packs them (row by row, each tile in the first place it fits, a gap
filled by a later small tile). A tile wider than the grid takes the whole row.
*/
export function packRows(sizes: readonly Shape[], columns: number): number {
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
    const span = spanOf(size);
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
export function hasFreeCell(sizes: readonly Shape[], columns: number): boolean {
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
}

/**
How tall a board's rows are in the room it has. Every row fits when each
can be at least `least`: they share the room, up to `most` each. When they
cannot, the board scrolls, and its rows are as tall as lets a whole number
of them fill the room exactly, so wherever it comes to rest no row is cut.
*/
export function fitRows({ space, rows, gap, least, most }: RowRoom): {
  height: number;
  scrolls: boolean;
} {
  if (rows <= 0 || space <= 0) return { height: least, scrolls: false };
  const share = (space - (rows - 1) * gap) / rows;
  if (share >= least) {
    return { height: Math.floor(Math.min(share, Math.max(most, least))), scrolls: false };
  }
  const shown = Math.max(1, Math.floor((space + gap) / (least + gap)));
  return { height: Math.floor((space - (shown - 1) * gap) / shown), scrolls: true };
}

/**
How many rows a growing tile takes on a fitted board: its size's, or as
many as hold what is in it, every row the board's one height.
*/
export function growRows({
  base,
  need,
  height,
  gap,
}: {
  base: number;
  need: number;
  height: number;
  gap: number;
}): number {
  return height <= 0 ? base : Math.max(base, Math.ceil((need + gap) / (height + gap) - 0.01));
}

/**
A length from a computed style, as a number of px, or 0.
*/
export function px(value: string): number {
  return Number(value.replace(/px$/, '')) || 0;
}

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
  /**
  The shortest a row may be (the theme's --wall-row-least): every tile's
  smallest size draws whole at it.
  */
  least: number;
}

/**
The height of a fitted board's rows: they share the room when each can be at
least the shortest a row may be, and otherwise a whole number of them fills it
and the board scrolls a row at a time. A row is never squeezed under the
shortest. A board of `fixed` rows keeps them one unit tall unless the room
needs them a little taller to end on a whole row.
*/
export function rowsFor(
  room: Room,
  sizes: readonly Shape[],
  rows: 'content' | 'fixed' | 'fit',
): { height: number; scrolls: boolean } {
  const isUnit = rows === 'fixed';
  return fitRows({
    space: room.space,
    rows: packRows(sizes, room.columns),
    gap: room.gap,
    least: isUnit ? Math.max(room.unit, room.least) : room.least,
    most: isUnit ? room.unit : Math.min(room.unit * MOST_ROW, Math.max(room.cell, room.unit)),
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
