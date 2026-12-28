import { useSyncExternalStore } from 'react';

/**
A place in the arrange bar that a board draws into: the bar names it as it
mounts and forgets it as it goes.
*/
function barSlot() {
  const slot: { element: HTMLElement | null } = { element: null };
  const listeners = new Set<() => void>();
  const set = (element: HTMLElement | null) => {
    if (slot.element === element) return;
    slot.element = element;
    for (const listener of listeners) listener();
  };
  const use = (): HTMLElement | null =>
    useSyncExternalStore(
      (listener) => {
        listeners.add(listener);
        return () => {
          listeners.delete(listener);
        };
      },
      () => slot.element,
    );
  return { set, use };
}

/*
Where the picked tile's controls are drawn while a board is arranged; the
picked tile draws them there, so nothing is laid over a tile's own buttons.
*/
const tileSlot = barSlot();

/*
Where the tiles that are not showing now are listed, inside the bar on
every width: as chips on a wide screen, one chip and its list on a phone.
*/
const awaySlot = barSlot();

/**
Names the bar's place for the picked tile's controls, or forgets it with null.
*/
export const setArrangeSlot = tileSlot.set;

/**
The bar's place for the picked tile's controls, when a bar is on the screen.
*/
export const useArrangeSlot = tileSlot.use;

/**
Names the bar's place for the tiles not showing now, or forgets it with null.
*/
export const setAwaySlot = awaySlot.set;

/**
The bar's place for the tiles not showing now, when a docked bar is on the screen.
*/
export const useAwaySlot = awaySlot.use;
