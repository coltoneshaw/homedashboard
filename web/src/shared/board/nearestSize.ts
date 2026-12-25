import { tileSpan } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import type { Placement } from './widget';

/**
The size a tile is drawn at when the one saved for it is no longer one its
widget offers: the offered size that changes the fewest cells; among those,
the same number of rows, then the nearest width, then the smaller. A size the
widget offers is its own. The saved layout is not touched: this is how it is
read, until a parent arranges.
*/
export function nearestSize(size: TileSize, offered: readonly TileSize[]): TileSize {
  if (offered.length === 0 || offered.includes(size)) return size;
  const was = tileSpan(size);
  const cost = (each: TileSize) => {
    const now = tileSpan(each);
    return [
      Math.abs(now.cols * now.rows - was.cols * was.rows),
      now.rows === was.rows ? 0 : 1,
      Math.abs(now.cols - was.cols),
      now.cols * now.rows,
    ] as const;
  };
  const best = offered.toSorted((one, other) => {
    const a = cost(one);
    const b = cost(other);
    return a[0] - b[0] || a[1] - b[1] || a[2] - b[2] || a[3] - b[3];
  })[0];
  return best ?? size;
}

/**
A board's tiles as drawn: each at a size its widget offers (`nearestSize`), the
tiles of a widget the registry does not know as they are. The same list when
nothing changes.
*/
export function offeredSizes(
  items: readonly Placement[],
  offeredBy: (widget: string) => readonly TileSize[] | undefined,
): readonly Placement[] {
  let isChanged = false;
  const out = items.map((placement) => {
    const offered = offeredBy(placement.widget);
    const size = offered ? nearestSize(placement.size, offered) : placement.size;
    if (size === placement.size) return placement;
    isChanged = true;
    return { ...placement, size };
  });
  return isChanged ? out : items;
}
