// Brings the tile with this id into view, scrolling only as far as it must.
// Says whether the tile was on the page; a tile not drawn yet is left for a later try.
export function didScrollToTile(id: string): boolean {
  const tile = document.querySelector<HTMLElement>(`[data-tile-id="${CSS.escape(id)}"]`);
  if (!tile) return false;
  tile.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  return true;
}

// The board's own box for the tile with this id, the one that is picked and moved.
export function placementOf(id: string): HTMLElement | null {
  return document.querySelector<HTMLElement>(`[data-placement="${CSS.escape(id)}"]`);
}
