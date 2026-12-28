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
/**
A tile's shape: its size, or the cells it takes. One that begins a row
(`isRowStart`) starts under every tile before it (packPlaces).
*/
export type Shape = TileSize | { cols: number; rows: number; isRowStart?: boolean };

const isRowStart = (shape: Shape) => typeof shape !== 'string' && shape.isRowStart === true;

const isOn = (place: { row: number; rows: number }, row: number) =>
  place.row <= row && row < place.row + place.rows;

const spanOf = (shape: Shape) => (typeof shape === 'string' ? tileSpan(shape) : shape);

/**
The most cells a tile may take across or down, and the most columns a grid
may have: far past any board, so only a broken number meets it.
*/
const MOST_CELLS = 1000;

/**
A count of cells as a whole number from 1 to `MOST_CELLS`: a number that is
not finite (NaN from a size that is not "AxB", or Infinity) counts as 1, so
packing always ends.
*/
function cellCount(value: number): number {
  return Number.isFinite(value) ? Math.min(MOST_CELLS, Math.max(1, Math.floor(value))) : 1;
}

/**
Where each tile lands, as the first row it is on, how many rows it takes and
its first column,
packed the way the grid packs them (row by row, each tile in the first place
it fits, a gap filled by a later small tile). A tile wider than the grid
takes the whole row. It ends on any input: every count is made whole and
finite first, and the row below every taken row is always free.

With pages of `stride` rows (a board that scrolls), a tile no taller than a
page never crosses a page's end: it starts the next page instead. A tile that
begins a row starts under every tile before it, and no tile after it goes
higher: the board is stretches, each packed on its own.
*/
export function packPlaces(
  sizes: readonly Shape[],
  columns: number,
  stride = 0,
): { row: number; rows: number; col: number }[] {
  const page = cellCount(stride);
  const across = cellCount(columns);
  const taken: boolean[][] = [];
  const isFree = (row: number, col: number, wide: number, tall: number) => {
    for (let r = row; r < row + tall; r++) {
      for (let c = col; c < col + wide; c++) if (taken[r]?.[c] === true) return false;
    }
    return true;
  };
  const places: { row: number; rows: number; col: number }[] = [];
  // The first row the tiles from here on may take.
  let floor = 0;
  for (const size of sizes) {
    if (isRowStart(size)) floor = taken.length;
    const span = spanOf(size);
    const wide = Math.min(cellCount(span.cols), across);
    const tall = cellCount(span.rows);
    const isPaged = stride > 0 && tall <= page;
    let place: { row: number; rows: number; col: number } | undefined;
    // A paged tile may skip to the next page, past every taken row.
    const last = isPaged ? taken.length + page : taken.length;
    for (let row = floor; !place && row <= last; row++) {
      if (isPaged && Math.floor(row / page) !== Math.floor((row + tall - 1) / page)) continue;
      for (let col = 0; !place && col + wide <= across; col++) {
        if (!isFree(row, col, wide, tall)) continue;
        for (let r = row; r < row + tall; r++) {
          const line = (taken[r] ??= []);
          for (let c = col; c < col + wide; c++) line[c] = true;
        }
        place = { row, rows: tall, col };
      }
    }
    places.push(place ?? { row: taken.length, rows: tall, col: 0 });
  }
  return places;
}

/**
The room left at the end of each stretch, where the tile after it begins a
row: the cells right of the last tile on the stretch's last row, as high as
they are free, never above where the stretch begins. Arranging draws it so the break can be seen. Nothing for a
stretch whose last row is full.
*/
export function rowEnds(
  shapes: readonly Shape[],
  places: readonly { row: number; rows: number; col: number }[],
  columns: number,
): { row: number; rows: number; col: number; cols: number }[] {
  const across = cellCount(columns);
  const ends: { row: number; rows: number; col: number; cols: number }[] = [];
  // Where the stretch being ended begins: never above it, into the one before.
  let top = 0;
  for (const [at, shape] of shapes.entries()) {
    if (at === 0 || !isRowStart(shape)) continue;
    const before = places.slice(0, at).map((place, each) => ({
      ...place,
      cols: Math.min(cellCount(spanOf(shapes[each] ?? '1x1').cols), across),
    }));
    const bottom = Math.max(0, ...before.map((place) => place.row + place.rows));
    const last = bottom - 1;
    const col = Math.max(
      0,
      ...before.filter((place) => isOn(place, last)).map((place) => place.col + place.cols),
    );
    const from = top;
    top = bottom;
    if (bottom === 0 || col >= across) continue;
    let row = last;
    while (
      row > from &&
      before.every((place) => !isOn(place, row - 1) || place.col + place.cols <= col)
    )
      row--;
    ends.push({ row, rows: bottom - row, col, cols: across - col });
  }
  return ends;
}

/**
How many rows a board's tiles take on a grid this many across.
*/
export function packRows(sizes: readonly Shape[], columns: number): number {
  return Math.max(0, ...packPlaces(sizes, columns).map((place) => place.row + place.rows));
}

/**
The rows a board showing `shown` rows at once can rest on with no tile cut at
its top or bottom edge, and how many rows it must scroll through to reach the
last of them (past its own last row when that rest leaves room below). Nothing
when it cannot start whole or some tile is never whole at any rest.
*/
export function restRows(
  places: readonly { row: number; rows: number }[],
  rows: number,
  shown: number,
): { rests: number[]; end: number } | undefined {
  const isClean = (line: number) =>
    places.every((place) => line <= place.row || line >= place.row + place.rows);
  const rests: number[] = [];
  for (let start = 0; start < Math.max(1, rows); start++) {
    if (isClean(start) && (start + shown >= rows || isClean(start + shown))) rests.push(start);
  }
  const isEachWhole = places.every((place) =>
    rests.some((start) => start <= place.row && place.row + place.rows <= start + shown),
  );
  return isEachWhole && rests[0] === 0
    ? { rests, end: Math.max(rows, (rests.at(-1) ?? 0) + shown) }
    : undefined;
}

/**
Whether packing these tiles this many across leaves a cell empty above the
row the last tile starts on: a wide tile dropped under a tall one, with the
room beside the tall one left empty.
*/
export function hasHoles(sizes: readonly Shape[], columns: number): boolean {
  const across = Math.max(1, Math.floor(columns));
  const places = packPlaces(sizes, across);
  const last = Math.max(0, ...places.map((place) => place.row));
  const taken = places.reduce(
    (sum, place, at) =>
      sum +
      Math.min(spanOf(sizes[at] ?? '1x1').cols, across) *
        Math.max(0, Math.min(place.rows, last - place.row)),
    0,
  );
  return taken < last * across;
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

`keep` is a row height already settled (the rows the tiles' own sizes give):
the rows keep it, and what does not fit in the room scrolls. Rows a growing
tile takes past its size are added this way, so growing never changes the
rows' height: otherwise a tile two rows tall can make every row shorter, need
three, and the rows go back.

`stride` packs the tiles in pages of that many rows (packPlaces).
*/
export function rowsFor(
  room: Room,
  sizes: readonly Shape[],
  rows: 'content' | 'fixed' | 'fit',
  keep = 0,
  stride = 0,
): { height: number; scrolls: boolean; rests: readonly number[]; end: number } {
  const isUnit = rows === 'fixed';
  const places = packPlaces(sizes, room.columns, stride);
  const count = Math.max(0, ...places.map((place) => place.row + place.rows));
  if (keep > 0) return keptRows(room, places, count, keep);
  const least = isUnit ? Math.max(room.unit, room.least) : room.least;
  const fit = fitRows({
    space: room.space,
    rows: count,
    gap: room.gap,
    least,
    most: isUnit ? room.unit : Math.min(room.unit * MOST_ROW, Math.max(room.cell, room.unit)),
  });
  if (!fit.scrolls) return { ...fit, rests: [], end: count };
  const shown = showRows({ places, rows: count, space: room.space, gap: room.gap, least });
  const height = Math.floor((room.space - (shown.count - 1) * room.gap) / shown.count);
  return shown.count >= count
    ? { height, scrolls: false, rests: [], end: count }
    : { height, scrolls: true, rests: shown.rests, end: shown.end };
}

/**
The rows of a board with growing tiles (`shapes`, their grown rows in): as
rowsFor gives them where the whole board fits the room at rows no shorter
than the shortest a row may be and that still hold every grown tile at its
rows (`canHold`), else at the height the tiles' own sizes (`own`) give.
Growing then never squeezes the rows under the shortest: there a tile two
rows tall could make every row shorter, need three, and the rows go back, so
it settled a row too tall.
*/
export function grownRows(
  room: Room,
  own: readonly Shape[],
  shapes: readonly Shape[],
  rows: 'content' | 'fixed' | 'fit',
  canHold: (height: number) => boolean = () => true,
): { height: number; scrolls: boolean; rests: readonly number[]; end: number } {
  const free = rowsFor(room, shapes, rows);
  return rows !== 'fit' || (!free.scrolls && free.height >= room.least && canHold(free.height))
    ? free
    : rowsFor(room, shapes, rows, rowsFor(room, own, rows).height);
}

/**
The rows at a height already settled (rowsFor's `keep`): all of them when they
fit the room, else as many as the room shows at once, resting where no tile is
cut, or on each tile's top where no rest shows them all whole.
*/
function keptRows(
  room: Room,
  places: readonly { row: number; rows: number }[],
  count: number,
  height: number,
): { height: number; scrolls: boolean; rests: readonly number[]; end: number } {
  const shown = rowsShown(height, room);
  if (shown >= count) return { height, scrolls: false, rests: [], end: count };
  const clean = restRows(places, count, shown);
  if (clean) return { height, scrolls: true, ...clean };
  const last = count - shown;
  const rests = [...new Set([0, ...places.map((place) => Math.min(place.row, last))])].toSorted(
    (a, b) => a - b,
  );
  return { height, scrolls: true, rests, end: Math.max(count, (rests.at(-1) ?? 0) + shown) };
}

/**
How far under the shortest a row may go so that no tile is cut at rest.
*/
const GIVE = 0.8;

/**
How far under the shortest a row may go so that the whole board shows and
nothing scrolls: a few pixels on the wall, never enough to cut a tile.
*/
const WHOLE_GIVE = 0.95;

/**
How many rows a scrolling board shows at once, and the rows it rests on, so
that at rest no tile is cut by its top or bottom edge. Every row when they
fit a twentieth under the shortest (nothing scrolls); else as many as fit at the
shortest row if that works; otherwise fewer, but never fewer than its tallest
tile takes; otherwise more, with rows down to a fifth under the shortest (the
floor gives way rather than a tile being cut). Past that, it rests on the top
of each tile; and a tile taller than the room can hold at all is read a row at a time.
*/
function showRows({
  places,
  rows,
  space,
  gap,
  least,
}: {
  places: readonly { row: number; rows: number }[];
  rows: number;
  space: number;
  gap: number;
  least: number;
}): { count: number; rests: readonly number[]; end: number } {
  // The whole board in view beats any scroll: the floor gives way a little for it first.
  if ((space - (rows - 1) * gap) / rows >= least * WHOLE_GIVE) {
    return { count: rows, rests: [], end: rows };
  }
  const atFloor = Math.max(1, Math.floor((space + gap) / (least + gap)));
  const tallest = Math.max(1, ...places.map((place) => place.rows));
  for (let count = Math.min(atFloor, rows); count >= tallest; count--) {
    const fit = restRows(places, rows, count);
    if (fit) return { count, ...fit };
  }
  for (let count = Math.max(atFloor + 1, tallest); count <= rows; count++) {
    // Every row at once was tried first, at the smaller give.
    if (count === rows || (space - (count - 1) * gap) / count < least * GIVE) break;
    const fit = restRows(places, rows, count);
    if (fit) return { count, ...fit };
  }
  // Tall tiles side by side but out of step: no rest shows them all whole.
  // It rests on each tile's top instead, so scrolling to a tile shows it whole.
  // A tile taller than the room can hold even then is never whole: it rests
  // on every row, so each part of it can be read.
  const isTallestShown = (space - (tallest - 1) * gap) / tallest >= least * GIVE;
  const count = isTallestShown
    ? Math.max(tallest, Math.min(atFloor, rows))
    : Math.min(atFloor, rows);
  const last = Math.max(0, rows - count);
  const tops = isTallestShown
    ? places.map((place) => Math.min(place.row, last))
    : Array.from({ length: last + 1 }, (_, start) => start);
  const rests = [...new Set([0, ...tops])].toSorted((a, b) => a - b);
  return { count, rests, end: Math.max(rows, (rests.at(-1) ?? 0) + count) };
}

/**
How many whole rows the room shows at once.
*/
export function rowsShown(height: number, room: Room | undefined): number {
  return room ? Math.max(1, Math.floor((room.space + room.gap) / (height + room.gap))) : 1;
}

/**
Where each page of a board starts, by row: as many whole rows as the room
shows, ending where no tile is cut, so every page shows only whole tiles. A
page never starts below the top of a tile no page has shown whole yet, so
every tile is whole on some page, in any arrangement.
*/
export function pagesOf(
  rests: readonly number[],
  height: number,
  room: Room,
  places: readonly { row: number; rows: number }[],
): number[] {
  const shown = rowsShown(height, room);
  const pages = [0];
  const isWholeOn = (start: number, place: { row: number; rows: number }) =>
    start <= place.row && place.row + place.rows <= start + shown;
  let start = 0;
  for (;;) {
    // Tiles no page has shown whole, that start below this page's top (one
    // that starts higher is taller than a page and is never whole anywhere).
    const waiting = places.filter(
      (place) => place.row > start && pages.every((each) => !isWholeOn(each, place)),
    );
    if (waiting.length === 0) break;
    const first = Math.min(...waiting.map((place) => place.row));
    const limit = Math.min(start + shown, first);
    const next = rests.findLast((rest) => rest > start && rest <= limit) ?? first;
    pages.push(next);
    start = next;
  }
  return pages;
}

/**
A board's rows (rowsFor, or `fitted` where they are already found) and where
each tile lands. A board that scrolls is packed in pages of the rows it
shows, so no tile that fits on a page crosses a page's end: its rows keep
their height, and the tiles after it move down.
*/
export function pagedRows(
  room: Room,
  shapes: readonly Shape[],
  rows: 'content' | 'fixed' | 'fit',
  fitted = rowsFor(room, shapes, rows),
) {
  if (!fitted.scrolls) return { fitted, places: packPlaces(shapes, room.columns) };
  const shown = rowsShown(fitted.height, room);
  return {
    fitted: rowsFor(room, shapes, rows, fitted.height, shown),
    places: packPlaces(shapes, room.columns, shown),
  };
}

/**
The most rows a room shows at once: as many as fit with rows down to the
give a scrolling board allows under the shortest. A tile is never taller.
*/
export function mostRows(room: Room): number {
  return Math.max(1, Math.floor((room.space + room.gap) / (room.least * GIVE + room.gap)));
}

/**
How a board of these shapes lays out in a room: how many rows it packs to,
whether it scrolls, and how many pages it is.
*/
function layoutOf(room: Room, shapes: readonly Shape[], rows: 'content' | 'fixed' | 'fit') {
  const { fitted, places } = pagedRows(room, shapes, rows);
  const bottom = Math.max(0, ...places.map((place) => place.row + place.rows));
  const starts = fitted.scrolls ? pagesOf(fitted.rests, fitted.height, room, places) : [0];
  const shown = rowsShown(fitted.height, room);
  // The page each tile is first whole on (-1 for one no page shows whole).
  const pageOf = places.map((place) =>
    starts.findIndex((start) => start <= place.row && place.row + place.rows <= start + shown),
  );
  return { bottom, scrolls: fitted.scrolls, starts, places, pageOf, height: fitted.height };
}

/**
Rows a tile that left rows out takes past its shape, up to what it asks
for (`wants`: rows by place), one at a time, only into free cells under it:
no other tile moves, the board packs to no more rows, every page starts where
it did, every tile (the claimant too) stays whole on the page it was on, and
every row is as tall as before. Never past the rows a page shows (`most`). Tiles ask in
place order, so where two want the same room the earlier one takes it. A
board with no free cell keeps every tile as it was.
*/
export function claimRows({
  room,
  shapes,
  wants,
  rows,
  most,
}: {
  room: Room;
  shapes: readonly Shape[];
  wants: Readonly<Record<number, number>>;
  rows: 'content' | 'fixed' | 'fit';
  most: number;
}): Record<number, number> {
  const before = layoutOf(room, shapes, rows);
  const hasRoom = (next: readonly Shape[]) => {
    const after = layoutOf(room, next, rows);
    return (
      after.height === before.height &&
      after.scrolls === before.scrolls &&
      after.starts.join(' ') === before.starts.join(' ') &&
      after.pageOf.join(' ') === before.pageOf.join(' ') &&
      after.bottom <= before.bottom &&
      after.places.every((place, at) => {
        const was = before.places[at];
        return at === claimant || (place.row === was?.row && place.col === was.col);
      })
    );
  };
  let current = shapes.map((shape) => spanOf(shape));
  const claims: Record<number, number> = {};
  let claimant = -1;
  const order = Object.entries(wants).toSorted(([a], [b]) => Number(a) - Number(b));
  for (const [place, asked] of order) {
    const at = Number(place);
    claimant = at;
    const taller = (from: typeof current) =>
      from.map((each, place) => (place === at ? { ...each, rows: each.rows + 1 } : each));
    let next = taller(current);
    while ((claims[at] ?? 0) < asked && (current[at]?.rows ?? most) < most && hasRoom(next)) {
      current = next;
      claims[at] = (claims[at] ?? 0) + 1;
      next = taller(current);
    }
  }
  return claims;
}

/**
The sizes a tile offers, as its widget lists them, and those a fitted board
never steps it down to on its own (a parent may still choose them).
*/
export interface Offer {
  sizes: readonly TileSize[];
  lastSizes?: readonly TileSize[];
}

/**
How a fitted board is drawn: its tiles in this order (`order`, places among
the board's tiles) at these sizes (`sizes`, by the same places as the board's).
*/
export interface Plan {
  order: number[];
  sizes: TileSize[];
}

const areaOf = (size: TileSize) => tileSpan(size).cols * tileSpan(size).rows;

/**
Packs tiles in pages of `shown` rows, the way the grid packs them: each in the
first place it fits. A tile that would cross a page's end first takes the
largest size it offers that is whole on that page; else the first later tile
that fits whole there goes before it; else it starts the next page, as
packPlaces puts it. A tile taller than a page takes the largest size it
offers that is whole on its page, or else goes where it is. `forced` holds a
tile's size, by its place.
*/
function packOnPages(
  sizes: readonly TileSize[],
  offers: readonly Offer[],
  columns: number,
  shown: number,
  forced: Readonly<Record<number, TileSize>>,
): Plan {
  const across = cellCount(columns);
  const taken: boolean[][] = [];
  const isFree = (row: number, col: number, wide: number, tall: number) => {
    for (let r = row; r < row + tall; r++) {
      for (let c = col; c < col + wide; c++) if (taken[r]?.[c] === true) return false;
    }
    return true;
  };
  const pageOf = (row: number) => Math.floor(row / cellCount(shown));
  // As packPlaces finds a place, so the two agree: the first free one, or
  // the first column of the row under every tile.
  const firstFit = (size: TileSize, isPaged = false) => {
    const span = tileSpan(size);
    const wide = Math.min(cellCount(span.cols), across);
    const tall = cellCount(span.rows);
    const last = isPaged ? taken.length + cellCount(shown) : taken.length;
    for (let row = 0; row <= last; row++) {
      if (isPaged && tall <= cellCount(shown) && pageOf(row) !== pageOf(row + tall - 1)) continue;
      for (let col = 0; col + wide <= across; col++) {
        if (isFree(row, col, wide, tall)) return { row, col, wide, tall };
      }
    }
    return { row: taken.length, col: 0, wide, tall };
  };
  const take = ({ row, col, wide, tall }: ReturnType<typeof firstFit>) => {
    for (let r = row; r < row + tall; r++) {
      const line = (taken[r] ??= []);
      for (let c = col; c < col + wide; c++) line[c] = true;
    }
  };
  const isWholeOn = (place: ReturnType<typeof firstFit>, page: number) =>
    pageOf(place.row) === page && pageOf(place.row + place.tall - 1) === page;
  const plan: Plan = { order: [], sizes: [...sizes] };
  const waiting = sizes.map((_, at) => at);
  while (waiting.length > 0) {
    const at = waiting[0] ?? 0;
    const size = forced[at] ?? sizes[at] ?? '1x1';
    const place = firstFit(size);
    const page = pageOf(place.row);
    const tall = tileSpan(size).rows;
    if (isWholeOn(place, page)) {
      take(place);
      plan.order.push(waiting.shift() ?? at);
      plan.sizes[at] = size;
      continue;
    }
    // A smaller size of its own, whole on this page: the largest, then its
    // own order. Never a size it keeps for a parent to choose.
    const offer = offers[at];
    const smaller =
      offer && forced[at] === undefined
        ? offer.sizes
            .filter(
              (each) =>
                areaOf(each) < areaOf(size) &&
                !offer.lastSizes?.includes(each) &&
                isWholeOn(firstFit(each), page),
            )
            .toSorted((a, b) => areaOf(b) - areaOf(a))[0]
        : undefined;
    if (smaller) {
      take(firstFit(smaller));
      plan.order.push(waiting.shift() ?? at);
      plan.sizes[at] = smaller;
      continue;
    }
    // A tile taller than a page with no size that is whole on one goes where it is.
    if (tall > cellCount(shown)) {
      take(place);
      plan.order.push(waiting.shift() ?? at);
      plan.sizes[at] = size;
      continue;
    }
    // A later tile that fits whole on this page goes first.
    const later = waiting
      .slice(1)
      .find((each) => isWholeOn(firstFit(forced[each] ?? sizes[each] ?? '1x1'), page));
    if (later !== undefined) {
      const laterSize = forced[later] ?? sizes[later] ?? '1x1';
      take(firstFit(laterSize));
      plan.order.push(later);
      plan.sizes[later] = laterSize;
      waiting.splice(waiting.indexOf(later), 1);
      continue;
    }
    take(firstFit(size, true));
    plan.order.push(waiting.shift() ?? at);
    plan.sizes[at] = size;
  }
  return plan;
}

/**
The page each tile of a plan is first whole on, by its place among the
board's tiles, and how many pages there are.
*/
function pagesOfPlan(room: Room, plan: Plan, rows: 'content' | 'fixed' | 'fit') {
  const shapes = plan.order.map((at) => plan.sizes[at] ?? '1x1');
  const { fitted, places } = pagedRows(room, shapes, rows);
  const starts = fitted.scrolls ? pagesOf(fitted.rests, fitted.height, room, places) : [0];
  const shown = rowsShown(fitted.height, room);
  const page: number[] = [];
  for (const [step, at] of plan.order.entries()) {
    const place = places[step];
    page[at] = place
      ? starts.findIndex((start) => start <= place.row && place.row + place.rows <= start + shown)
      : -1;
  }
  return { page, count: starts.length };
}

/**
How a fitted board that does not fit on one page is drawn, so that no page
but the last keeps an empty cell a later tile could fill (packOnPages), and
the last page never holds a single tile while a tile on the page before can
make room for it: nearest that page's end first, a tile there takes its next
smaller size (never one it keeps for when nothing else fits), so long as no
other tile changes page. A tile still alone on the last page takes the largest
size it offers that keeps every tile on its page. Never more pages than the board drawn as it is; a
board that fits on one page is drawn as it is, but for a tile whose list
shows nothing at its size (`floors`, withFloors).
*/
export function planBoard({
  room,
  sizes,
  offers,
  rows,
  floors = {},
}: {
  room: Room;
  sizes: readonly TileSize[];
  offers: readonly Offer[];
  rows: 'content' | 'fixed' | 'fit';
  floors?: Readonly<Record<number, number>>;
}): Plan {
  const plan = packedPlan(room, sizes, offers, rows);
  return rows === 'fit' ? withFloors(room, plan, offers, floors) : plan;
}

/**
How many pages of a plan hold a single tile.
*/
function lonePages(room: Room, plan: Plan): number {
  const { page, count } = pagesOfPlan(room, plan, 'fit');
  const held = Array.from({ length: count }, (_, at) => page.filter((each) => each === at).length);
  return held.filter((tiles) => tiles === 1).length;
}

/**
The next smaller size a tile offers, never a size kept for a parent and never
below its floor.
*/
function stepDown(offer: Offer | undefined, size: TileSize, floor: number): TileSize | undefined {
  return offer?.sizes
    .filter(
      (each) =>
        !offer.lastSizes?.includes(each) &&
        areaOf(each) < areaOf(size) &&
        tileSpan(each).rows >= floor,
    )
    .toSorted((a, b) => areaOf(b) - areaOf(a))[0];
}

/**
A tile with a floor (the rows its list needs to show even its first thing,
by place) that its size does not reach takes the smallest size it offers
that does, never a last size, in its place: no other tile is reordered. A
size that keeps every other tile on its page comes first. Else, rather than
leave a blank tile with a count, it may move itself and the tiles after it
on, every tile whole, never a tile before it: and where that leaves a page
of a single tile, the tiles after it step down, the last first, until none
does. Otherwise it stays, and its list shows its count.
*/
function withFloors(
  room: Room,
  start: Plan,
  offers: readonly Offer[],
  floors: Readonly<Record<number, number>>,
): Plan {
  let plan = start;
  for (const [key, floor] of Object.entries(floors)) {
    const at = Number(key);
    const size = plan.sizes[at];
    const offer = offers[at];
    if (!size || !offer || tileSpan(size).rows >= floor) continue;
    const before = pagesOfPlan(room, plan, 'fit');
    const lone = lonePages(room, plan);
    const step = plan.order.indexOf(at);
    const after = plan.order.slice(step + 1);
    const tries = offer.sizes
      .filter((each) => tileSpan(each).rows >= floor && !offer.lastSizes?.includes(each))
      .toSorted((a, b) => areaOf(a) - areaOf(b))
      .map((each): Plan => ({ order: plan.order, sizes: plan.sizes.with(at, each) }));
    const keeps = tries.find((tried) => {
      const now = pagesOfPlan(room, tried, 'fit');
      return (
        now.count <= before.count &&
        now.page.every((page, each) => each === at || page === before.page[each])
      );
    });
    const isFair = (tried: Plan) =>
      pagesOfPlan(room, tried, 'fit').page.every(
        (page, each) =>
          page >= 0 && (after.includes(each) || each === at || page === before.page[each]),
      );
    const movesOn = keeps
      ? undefined
      : tries
          .map((tried) => {
            // The tiles after it step down, the last first, while a page holds one tile.
            let next = tried;
            for (const each of after.toReversed()) {
              if (lonePages(room, next) <= lone) break;
              const smaller = stepDown(offers[each], next.sizes[each] ?? '1x1', floors[each] ?? 0);
              const stepped = smaller && {
                order: next.order,
                sizes: next.sizes.with(each, smaller),
              };
              // Only a step that leaves fewer pages of one tile is kept.
              if (stepped && lonePages(room, stepped) < lonePages(room, next)) next = stepped;
            }
            return next;
          })
          .find((tried) => isFair(tried) && lonePages(room, tried) <= lone);
    const taller = keeps ?? movesOn;
    if (taller) plan = taller;
  }
  return plan;
}

/**
The plan before floors: the tiles as they are, or packed page by page when
the board scrolls (planBoard).
*/
function packedPlan(
  room: Room,
  sizes: readonly TileSize[],
  offers: readonly Offer[],
  rows: 'content' | 'fixed' | 'fit',
): Plan {
  const asIs: Plan = { order: sizes.map((_, at) => at), sizes: [...sizes] };
  const before = rowsFor(room, sizes, rows);
  if (rows !== 'fit' || !before.scrolls) return asIs;
  const shown = rowsShown(before.height, room);
  const fewest = (plan: Plan) => pagesOfPlan(room, plan, rows);
  let plan = packOnPages(sizes, offers, room.columns, shown, {});
  let pages = fewest(plan);
  if (pages.count > fewest(asIs).count) {
    plan = asIs;
    pages = fewest(asIs);
  }
  const last = pages.count - 1;
  const alone = pages.page.flatMap((page, at) => (page === last ? at : []));
  if (last < 1 || alone.length !== 1) return plan;
  const lone = alone[0] ?? 0;
  const nearest = plan.order.filter((at) => pages.page[at] === last - 1).toReversed();
  for (const at of nearest) {
    const size = plan.sizes[at] ?? '1x1';
    const offer = offers[at];
    const step = offer?.sizes
      .filter((each) => !offer.lastSizes?.includes(each) && areaOf(each) < areaOf(size))
      .toSorted((a, b) => areaOf(b) - areaOf(a))[0];
    if (!step) continue;
    const tried = packOnPages(sizes, offers, room.columns, shown, { [at]: step });
    const after = fewest(tried);
    const isKept = after.page.every((page, each) => each === lone || page === pages.page[each]);
    if (isKept && after.count < pages.count) return tried;
  }
  // Left alone on the last page, it takes the largest size it offers that
  // keeps every tile on its page: a page of one small tile wastes the page.
  const loneOffer = offers[lone];
  const grown = (loneOffer?.sizes ?? [])
    .filter(
      (size) =>
        areaOf(size) > areaOf(plan.sizes[lone] ?? '1x1') && !loneOffer?.lastSizes?.includes(size),
    )
    .toSorted((a, b) => areaOf(b) - areaOf(a))
    .map((size) => packOnPages(sizes, offers, room.columns, shown, { [lone]: size }))
    .find((tried) => {
      const after = fewest(tried);
      return after.count === pages.count && after.page.every((page, at) => page === pages.page[at]);
    });
  return grown ?? plan;
}
