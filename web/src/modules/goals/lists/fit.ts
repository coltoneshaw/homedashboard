/**
What a part of a list tile costs, in single-line rows, so a tile can say what fits. A tile's height is its shape, so the number of rows a size holds is fixed; these are the shares of it.
*/
export const cost = {
  row: 1,
  twoLines: 1.3,
  heading: 0.8,
  more: 0.7,
} as const;

/**
The room each shape of tile has for rows, under its label row.
*/
export const room = { '1x1': 3, '2x1': 3.6, '2x2': 9.2 } as const;

/**
The items that fit in `budget`, in order, each costing `weight`. Stops at the first that does not.
*/
export function fitting<T>(items: readonly T[], budget: number, weight: number): readonly T[] {
  return items.slice(0, Math.max(0, Math.floor(budget / weight + 1e-9)));
}
