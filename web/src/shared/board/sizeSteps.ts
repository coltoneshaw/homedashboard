import { tileSpan } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';

/**
A tile's shapes from smallest to biggest: by the cells they take, then the
wider first. The size steps walk this order.
*/
function sizeSteps(sizes: readonly TileSize[]): readonly TileSize[] {
  const area = (size: TileSize) => tileSpan(size).cols * tileSpan(size).rows;
  return sizes.toSorted(
    (one, other) => area(one) - area(other) || tileSpan(one).cols - tileSpan(other).cols,
  );
}

/**
The shape one step smaller or bigger than this one among those allowed, if there is one.
*/
export function stepSize(
  sizes: readonly TileSize[],
  size: TileSize,
  by: -1 | 1,
): TileSize | undefined {
  const steps = sizeSteps(sizes);
  const at = steps.indexOf(size);
  return at === -1 ? undefined : steps[at + by];
}

/**
A shape in words: "2 × 1".
*/
export function sizeWords(size: TileSize): string {
  const { cols, rows } = tileSpan(size);
  return `${cols} × ${rows}`;
}
