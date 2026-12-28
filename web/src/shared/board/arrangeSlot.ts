import { useSyncExternalStore } from 'react';

/**
Where the picked tile's controls are drawn while a board is arranged: the
place in the arrange bar kept for them. The bar names it as it mounts and
forgets it as it goes; the picked tile draws its controls there, so nothing
is laid over a tile's own buttons.
*/
const slot: { element: HTMLElement | null } = { element: null };
const listeners = new Set<() => void>();

/**
Names the bar's place for the picked tile's controls, or forgets it with null.
*/
export function setArrangeSlot(element: HTMLElement | null) {
  if (slot.element === element) return;
  slot.element = element;
  for (const listener of listeners) listener();
}

/**
The bar's place for the picked tile's controls, when a bar is on the screen.
*/
export function useArrangeSlot(): HTMLElement | null {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => slot.element,
  );
}
