import { describe, expect, it } from 'vitest';
import { claimRows, packPlaces, pagesOf, rowsFor, rowsShown, tileSpan } from '@/shared/ds';
import type { Room, Shape, TileSize } from '@/shared/ds';
import { houseBoard } from '@/modules/house/houseBoard';
import { startingBoard } from '@/modules/today/todayBoard';
import { modules } from './modules';

/*
A tile whose list leaves rows out takes free cells under it (claimRows). It
never changes which page any other tile is on, nor where a page starts: on
every board in the app, at every window a board fits, the tile-to-page map
with claims is the map without them. The portrait sizes (768x1024, 390x844)
stack and scroll and claim nothing.
*/

/**
What a board's room measures at each window a board fits (the rooms in
boardFit.test.ts and FittedGrid.test.tsx).
*/
const rooms: readonly [string, Room][] = [
  ['2560x1440', { space: 1076, columns: 6, gap: 17, unit: 271, cell: 400, least: 288 }],
  ['1920x1080', { space: 800, columns: 6, gap: 13, unit: 203, cell: 300, least: 216 }],
  ['1440x900', { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 }],
  ['1280x800', { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 }],
  ['1024x768', { space: 608, columns: 4, gap: 12, unit: 188, cell: 226, least: 200 }],
];

/**
The page each tile is first whole on, and where each page starts.
*/
function pageMap(room: Room, shapes: readonly Shape[]) {
  const places = packPlaces(shapes, room.columns);
  const fitted = rowsFor(room, shapes, 'fit');
  const shown = rowsShown(fitted.height, room);
  const starts = fitted.scrolls ? pagesOf(fitted.rests, fitted.height, room, places) : [0];
  const pageOf = places.map((place) =>
    starts.findIndex((start) => start <= place.row && place.row + place.rows <= start + shown),
  );
  return { starts, pageOf };
}

/**
The map with every tile asking for as many rows as a page shows.
*/
function claimedMap(room: Room, sizes: readonly TileSize[]) {
  const most = Math.max(...sizes.map((size) => tileSpan(size).rows), 3);
  const wants = Object.fromEntries(sizes.map((_size, at) => [at, most]));
  const claims = claimRows({ room, shapes: sizes, wants, rows: 'fit', most });
  const claimed = sizes.map((size, at) => {
    const span = tileSpan(size);
    return { cols: span.cols, rows: span.rows + (claims[at] ?? 0) };
  });
  return pageMap(room, claimed);
}

const boards: readonly (readonly [string, readonly TileSize[]])[] = [
  ...modules.flatMap((module) =>
    (module.routes ?? []).flatMap((route) =>
      route.board
        ? [[route.board.key, route.board.defaults.map((placement) => placement.size)] as const]
        : [],
    ),
  ),
  // House keeps its board in its page (the route declares none, so nothing warms it).
  [houseBoard.key, houseBoard.defaults.map((placement) => placement.size)] as const,
  // Today with a family of four: a person card each.
  ['today, four people', startingBoard([1, 2, 3, 4]).map((placement) => placement.size)] as const,
];

describe('a claim keeps every tile on its page', () => {
  it('reads the boards the routes declare', () => {
    expect(boards.map(([key]) => key)).toEqual(
      expect.arrayContaining(['today', 'calendar', 'meals', 'house']),
    );
  });

  it.each(boards.flatMap(([key, sizes]) => rooms.map(([at, room]) => ({ key, sizes, at, room }))))(
    '$key at $at',
    ({ sizes, room }) => {
      expect(claimedMap(room, sizes)).toEqual(pageMap(room, sizes));
    },
  );

  // Arrangements a parent might make: a fixed walk through sizes, so the
  // test reads the same every run.
  const sizes: readonly TileSize[] = ['1x1', '2x1', '2x2', '1x2', '2x3', '4x1', '1x3', '3x1'];
  const arrangements = Array.from({ length: 60 }, (_, at) =>
    Array.from(
      { length: 4 + (at % 9) },
      (__, place) => sizes[(at * 7 + place * 3) % sizes.length] ?? '1x1',
    ),
  );
  it.each(rooms)('every arrangement at %s', (_, room) => {
    for (const arrangement of arrangements) {
      expect(claimedMap(room, arrangement)).toEqual(pageMap(room, arrangement));
    }
  });
});
