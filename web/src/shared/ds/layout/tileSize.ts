/**
A tile's shape in a TileGrid: how many cells wide by how many tall. "2x1"
is two across and one down. A grid with fewer columns than the tile asks
for gives it the whole row.
*/
export type TileSize = `${1 | 2 | 3 | 4 | 6}x${1 | 2 | 3}`;

/**
The cells a size takes, as numbers.
*/
export function tileSpan(size: TileSize): { cols: number; rows: number } {
  const [cols = '1', rows = '1'] = size.split('x', 2);
  return { cols: Number(cols), rows: Number(rows) };
}
