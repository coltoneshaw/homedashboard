/**
True when a key or a tap belongs to something laid over the board (a dialog,
a menu, the side panel) rather than to the board being arranged. A sheet
that holds the board is not over it.
*/
export function isInOtherLayer(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) return false;
  const layer = target.closest('[role="dialog"], [role="menu"], [role="listbox"]');
  return layer?.querySelector('[data-placement]') === null;
}
