import { useLayoutEffect, useRef } from 'react';
import type { RefObject } from 'react';
import { growRows } from './boardFit';
import { placedTiles } from './placedTiles';
import { tileSpan } from './tileSize';
import type { TileSize } from './tileSize';

/**
Rows given to growing tiles past their size, by their place among the tiles.
*/
export type Grown = Readonly<Record<number, number>>;

/**
Measures each growing tile (data-grows) at its own size and gives it the
rows that hold what is in it, as --grow-rows (TileGrid.module.css). It runs
when the rows change, when what is in a growing tile changes (a query that
answers late, an event added) and once the fonts have loaded. When the rows
change height a tile keeps at least the rows it was given before (`least`):
growing changes the rows' height, and at the new height it might fit in
fewer and shrink back, then grow again, forever. The first time what is in it
changes in a room it is measured afresh, so a tile whose content got shorter
gives rows back; after that it only grows (useGrowing says how it ends).
Every tile is let go first, then all are read, then all are set: one layout
for the lot, not one a tile.
*/
function measureGrowing(
  inner: HTMLElement,
  sizes: readonly TileSize[],
  height: number,
  gap: number,
  least: Grown,
): { grown: Grown; needs: Grown } {
  for (const tile of inner.querySelectorAll<HTMLElement>(':scope > [data-sized]')) {
    tile.style.removeProperty('--grow-rows');
  }
  // By each tile's own place: a tile not drawn yet never shifts the rest.
  const tiles = placedTiles(inner, sizes.length);
  const next: Record<number, number> = {};
  const needs: Record<number, number> = {};
  for (const [at, tile] of tiles.entries()) {
    const size = sizes[at];
    if (!tile || size === undefined || height <= 0 || tile.dataset['grows'] === undefined) continue;
    const base = tileSpan(size).rows;
    // The tile's whole height: scrollHeight leaves its border out.
    const body = tile.firstElementChild;
    const need =
      body instanceof HTMLElement ? body.scrollHeight + body.offsetHeight - body.clientHeight : 0;
    const tall = Math.max(growRows({ base, need, height, gap }), least[at] ?? 0);
    if (tall <= base) continue;
    next[at] = tall;
    needs[at] = need;
  }
  for (const [at, tall] of Object.entries(next)) {
    tiles[Number(at)]?.style.setProperty('--grow-rows', String(tall));
  }
  return { grown: next, needs };
}

/**
The most measuring passes one board runs in a frame.
*/
const MOST_PASSES = 4;

/**
What a board keeps between passes: the room it measured in, what it gave,
and whether a change of content has already taken rows back in that room.
*/
export interface Kept {
  key: string;
  grown: Grown;
  hasShrunk: boolean;
}

/**
The rows a pass must keep at least, and what the board keeps after it. A pass
for new rows, or a second change of content in the same room, keeps every
row it gave (it only grows); the first change of content in a room, or a new
room, measures afresh and may take rows back, once.
*/
export function planPass(
  before: Kept,
  key: string,
  isFresh: boolean,
): { least: Grown; after: (grown: Grown) => Kept } {
  const isSameRoom = before.key === key;
  const canShrink = !isSameRoom || (isFresh && !before.hasShrunk);
  return {
    least: canShrink ? {} : before.grown,
    after: (grown) => {
      const isSmaller =
        isSameRoom &&
        Object.entries(before.grown).some(([at, tall]) => (grown[Number(at)] ?? 0) < tall);
      return { key, grown, hasShrunk: (isSameRoom && before.hasShrunk) || isSmaller };
    },
  };
}

/**
A budget of passes: `take` says yes `most` times, then no until `refill`.
*/
export function passBudget(most: number) {
  let left = most;
  return {
    take: () => {
      if (left <= 0) return false;
      left -= 1;
      return true;
    },
    refill: () => {
      left = most;
    },
    isFull: () => left === most,
  };
}

/**
On a fitted board every row is one height, so a tile whose content cannot
shrink takes more rows instead of a taller one (measureGrowing).
*/
export function useGrowing({
  grid,
  sizes,
  room,
  height,
  gap,
  setGrown,
}: {
  grid: RefObject<HTMLDivElement | null>;
  sizes: readonly TileSize[];
  /**
  The room's size, as a key: while it stays the same and the rows change
  height a growing tile only grows, so the rows settle; when the window
  changes, or what is in it, it is measured afresh.
  */
  room: string;
  height: number;
  gap: number;
  /**
  The rows each growing tile takes, and the height its content needs, in px,
  by the same places.
  */
  setGrown: (next: Grown, needs: Grown) => void;
}) {
  const shape = sizes.join(' ');
  const kept = useRef<Kept>({ key: '', grown: {}, hasShrunk: false });
  useLayoutEffect(() => {
    const inner = grid.current;
    if (!inner) return undefined;
    const kinds = shape.split(' ').filter(Boolean) as TileSize[];
    const key = `${shape}|${room}`;
    // How it ends. Each pass goes one way: a pass for new rows, or a second
    // change of content in the same room, only grows a tile; the first change of
    // content in a room may shrink it, once. Rows only grow up to what the
    // content needs, so the passes stop. And no more than MOST_PASSES run in
    // one frame, whatever triggers them.
    const budget = passBudget(MOST_PASSES);
    let reset = 0;
    const pass = (isFresh = false) => {
      if (budget.isFull()) {
        reset = requestAnimationFrame(() => {
          budget.refill();
        });
      }
      if (!budget.take()) return;
      const plan = planPass(kept.current, key, isFresh);
      const { grown, needs } = measureGrowing(inner, kinds, height, gap, plan.least);
      kept.current = plan.after(grown);
      setGrown(grown, needs);
    };
    pass();
    let frame = 0;
    const later = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        pass(true);
      });
    };
    // What is in a growing tile changing: not the --grow-rows this sets on the tile itself.
    const watch = new MutationObserver(later);
    for (const tile of inner.querySelectorAll(':scope > [data-grows]')) {
      watch.observe(tile, { childList: true, subtree: true, characterData: true });
    }
    let isLive = true;
    // Not every document has fonts to wait for (a test's has none).
    if ('fonts' in document) {
      void document.fonts.ready.then(() => {
        if (isLive) pass(true);
      });
    }
    return () => {
      isLive = false;
      cancelAnimationFrame(frame);
      cancelAnimationFrame(reset);
      watch.disconnect();
    };
  }, [grid, shape, room, height, gap, setGrown]);
}
