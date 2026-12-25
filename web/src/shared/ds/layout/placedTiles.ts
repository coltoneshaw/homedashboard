/**
The sized tiles of a grid by their place among the tiles the grid counts:
by the place each wrote on its box (`data-place`), so a tile not drawn yet
leaves its own place empty and never shifts the rest. Tiles that wrote no
place are read in order, and only when as many are drawn as are counted.
*/
export function placedTiles(inner: HTMLElement, count: number): (HTMLElement | undefined)[] {
  const tiles = [...inner.children].filter(
    (child): child is HTMLElement =>
      child instanceof HTMLElement && child.dataset['sized'] !== undefined,
  );
  if (tiles.length > 0 && tiles.every((tile) => tile.dataset['place'] !== undefined)) {
    const placed: (HTMLElement | undefined)[] = Array.from({ length: count });
    for (const tile of tiles) {
      const at = Number(tile.dataset['place']);
      if (Number.isSafeInteger(at) && at >= 0 && at < count) placed[at] = tile;
    }
    return placed;
  }
  return tiles.length === count ? tiles : [];
}
