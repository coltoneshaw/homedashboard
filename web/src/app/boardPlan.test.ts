import { describe, expect, it } from 'vitest';
import { packPlaces, pagesOf, planBoard, rowsFor, rowsShown, tileSpan } from '@/shared/ds';
import type { Offer, Plan, Room, TileSize } from '@/shared/ds';
import { houseBoard } from '@/modules/house/houseBoard';
import { startingBoard } from '@/modules/today/todayBoard';
import { modules } from './modules';

/*
A fitted board that does not fit on one page is drawn so that no page but the
last keeps an empty cell that a tile on a later page could fill whole at the
size it is drawn at, and never with more pages than the board drawn as it is
(planBoard). On every board in the app, at every window a board fits, and on a
fixed walk through arrangements.
*/

const rooms: readonly [string, Room][] = [
  ['2560x1440', { space: 1076, columns: 6, gap: 17, unit: 271, cell: 400, least: 288 }],
  ['1920x1080', { space: 800, columns: 6, gap: 13, unit: 203, cell: 300, least: 216 }],
  ['1440x900', { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 }],
  ['1280x800', { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 }],
  ['1024x768', { space: 608, columns: 4, gap: 12, unit: 188, cell: 226, least: 200 }],
];

const widgets = new Map(
  modules.flatMap((module) => (module.widgets ?? []).map((widget) => [widget.id, widget])),
);

/**
What each tile offers: its widget's sizes, or its own size alone.
*/
function offersOf(placements: readonly { widget: string; size: TileSize }[]): Offer[] {
  return placements.map((placement) => {
    const widget = widgets.get(placement.widget);
    return widget
      ? { sizes: widget.sizes, ...(widget.lastSizes && { lastSizes: widget.lastSizes }) }
      : { sizes: [placement.size] };
  });
}

/**
The pages a plan draws, and the faults in it: an empty cell on a page before
the last that a tile on a later page fits whole into, at its drawn size.
*/
function faultsOf(room: Room, plan: Plan) {
  const shapes = plan.order.map((at) => plan.sizes[at] ?? '1x1');
  const places = packPlaces(shapes, room.columns);
  const fitted = rowsFor(room, shapes, 'fit');
  const starts = fitted.scrolls ? pagesOf(fitted.rests, fitted.height, room, places) : [0];
  const shown = rowsShown(fitted.height, room);
  const pageOf = places.map((place) =>
    starts.findIndex((start) => start <= place.row && place.row + place.rows <= start + shown),
  );
  const taken = new Set(
    places.flatMap((place, step) => {
      const { cols } = tileSpan(shapes[step] ?? '1x1');
      return Array.from({ length: place.rows * Math.min(cols, room.columns) }, (_, cell) => {
        const across = Math.min(cols, room.columns);
        return `${place.row + Math.floor(cell / across)} ${place.col + (cell % across)}`;
      });
    }),
  );
  const faults: string[] = [];
  const before = starts.slice(0, -1);
  for (const [page, start] of before.entries()) {
    const later = shapes.filter((_, step) => (pageOf[step] ?? 0) > page);
    for (const shape of later) {
      const span = tileSpan(shape);
      for (let row = start; row + span.rows <= start + shown; row++) {
        for (let col = 0; col + span.cols <= room.columns; col++) {
          const cells = Array.from(
            { length: span.rows * span.cols },
            (_, cell) => `${row + Math.floor(cell / span.cols)} ${col + (cell % span.cols)}`,
          );
          if (cells.every((cell) => !taken.has(cell)))
            faults.push(`${shape} fits page ${page + 1}`);
        }
      }
    }
  }
  return { pages: starts.length, faults: [...new Set(faults)] };
}

const boards: readonly (readonly [string, readonly { widget: string; size: TileSize }[]])[] = [
  ...modules.flatMap((module) =>
    (module.routes ?? []).flatMap((route) =>
      route.board ? [[route.board.key, route.board.defaults] as const] : [],
    ),
  ),
  [houseBoard.key, houseBoard.defaults] as const,
  ['today, four people', startingBoard([1, 2, 3, 4])] as const,
];

describe('no page but the last keeps a cell a later tile fits', () => {
  it.each(
    boards.flatMap(([key, placements]) =>
      rooms.map(([at, room]) => ({ key, placements, at, room })),
    ),
  )('$key at $at', ({ placements, room }) => {
    const sizes = placements.map((placement) => placement.size);
    const plan = planBoard({ room, sizes, offers: offersOf(placements), rows: 'fit' });
    const asIs = faultsOf(room, { order: sizes.map((_, at) => at), sizes: [...sizes] });
    const drawn = faultsOf(room, plan);
    expect(drawn.faults).toEqual([]);
    expect(drawn.pages).toBeLessThanOrEqual(asIs.pages);
  });

  // Arrangements a parent might make, each tile offering its size and the
  // smaller sizes after it in this list: a fixed walk, the same every run.
  const sizes: readonly TileSize[] = ['2x3', '4x1', '2x2', '1x3', '3x1', '2x1', '1x2', '1x1'];
  const arrangements = Array.from({ length: 60 }, (_, at) =>
    Array.from(
      { length: 4 + (at % 9) },
      (__, place) => sizes[(at * 7 + place * 3) % sizes.length] ?? '1x1',
    ),
  );
  it.each(rooms)('every arrangement at %s', (_, room) => {
    for (const arrangement of arrangements) {
      const offers = arrangement.map((size) => ({ sizes: sizes.slice(sizes.indexOf(size)) }));
      const plan = planBoard({ room, sizes: arrangement, offers, rows: 'fit' });
      const asIs = faultsOf(room, { order: arrangement.map((_, at) => at), sizes: arrangement });
      const drawn = faultsOf(room, plan);
      expect({ arrangement, faults: drawn.faults }).toEqual({ arrangement, faults: [] });
      expect(drawn.pages).toBeLessThanOrEqual(asIs.pages);
    }
  });
});
