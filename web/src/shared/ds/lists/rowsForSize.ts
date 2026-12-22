import { tileSpan } from '../layout/tileSize';
import type { TileSize } from '../layout/tileSize';

/**
How many rows a list tile has room for at a size. `byHeight` says how many
for a tile one, two and three cells tall; a tile taller than the table
uses its last entry.
*/
export function rowsForSize(size: TileSize, byHeight: readonly [number, ...number[]]): number {
  const index = Math.min(tileSpan(size).rows, byHeight.length) - 1;
  return byHeight[index] ?? byHeight[0];
}
