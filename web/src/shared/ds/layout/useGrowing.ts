import { useLayoutEffect, useRef } from 'react';
import type { RefObject } from 'react';
import { growRows } from './boardFit';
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
fewer and shrink back, then grow again, forever. When what is in it changes
it is measured afresh, so a tile whose content got shorter gives rows back.
Every tile is let go first, then all are read, then all are set: one layout
for the lot, not one a tile.
*/
function measureGrowing(
  inner: HTMLElement,
  sizes: readonly TileSize[],
  height: number,
  gap: number,
  least: Grown,
): Grown {
  const tiles = [...inner.children].filter(
    (child): child is HTMLElement =>
      child instanceof HTMLElement && child.dataset['sized'] !== undefined,
  );
  for (const tile of tiles) tile.style.removeProperty('--grow-rows');
  const next: Record<number, number> = {};
  for (const [at, tile] of tiles.entries()) {
    const size = sizes[at];
    if (size === undefined || height <= 0 || tile.dataset['grows'] === undefined) continue;
    const base = tileSpan(size).rows;
    const need = tile.firstElementChild?.scrollHeight ?? 0;
    const tall = Math.max(growRows({ base, need, height, gap }), least[at] ?? 0);
    if (tall > base) next[at] = tall;
  }
  for (const [at, tall] of Object.entries(next)) {
    tiles[Number(at)]?.style.setProperty('--grow-rows', String(tall));
  }
  return next;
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
  setGrown: (next: Grown) => void;
}) {
  const shape = sizes.join(' ');
  const kept = useRef<{ key: string; grown: Grown }>({ key: '', grown: {} });
  useLayoutEffect(() => {
    const inner = grid.current;
    if (!inner) return undefined;
    const kinds = shape.split(' ').filter(Boolean) as TileSize[];
    const key = `${shape}|${room}`;
    // `isFresh`: what is in a tile changed, so it may need fewer rows than before.
    const pass = (isFresh = false) => {
      const least = !isFresh && kept.current.key === key ? kept.current.grown : {};
      const grown = measureGrowing(inner, kinds, height, gap, least);
      kept.current = { key, grown };
      setGrown(grown);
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
      watch.disconnect();
    };
  }, [grid, shape, room, height, gap, setGrown]);
}
