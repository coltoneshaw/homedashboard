import { useLayoutEffect } from 'react';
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
answers late, an event added) and once the fonts have loaded.
*/
function measureGrowing(
  inner: HTMLElement,
  sizes: readonly TileSize[],
  height: number,
  gap: number,
): Grown {
  const tiles = [...inner.children].filter(
    (child): child is HTMLElement =>
      child instanceof HTMLElement && child.dataset['sized'] !== undefined,
  );
  const next: Record<number, number> = {};
  for (const [at, tile] of tiles.entries()) {
    tile.style.removeProperty('--grow-rows');
    const size = sizes[at];
    if (size === undefined || height <= 0 || tile.dataset['grows'] === undefined) continue;
    const base = tileSpan(size).rows;
    const need = tile.firstElementChild?.scrollHeight ?? 0;
    const tall = growRows({ base, need, height, gap });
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
  height,
  gap,
  setGrown,
}: {
  grid: RefObject<HTMLDivElement | null>;
  sizes: readonly TileSize[];
  height: number;
  gap: number;
  setGrown: (next: Grown) => void;
}) {
  const shape = sizes.join(' ');
  useLayoutEffect(() => {
    const inner = grid.current;
    if (!inner) return undefined;
    const kinds = shape.split(' ').filter(Boolean) as TileSize[];
    const pass = () => {
      setGrown(measureGrowing(inner, kinds, height, gap));
    };
    pass();
    let frame = 0;
    const later = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(pass);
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
        if (isLive) pass();
      });
    }
    return () => {
      isLive = false;
      cancelAnimationFrame(frame);
      watch.disconnect();
    };
  }, [grid, shape, height, gap, setGrown]);
}
