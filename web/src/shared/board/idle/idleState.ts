import { useSyncExternalStore } from 'react';

/**
Whether the screen is idle, held outside any one shell: a wall that goes idle
in Admin and moves to Today under its photos keeps them up, as the new
page's `IdleHost` reads the same answer.
*/
const state = { isIdle: false, isCovered: false };
const listeners = new Set<() => void>();

/**
Says the screen is idle, or woken.
*/
export function setIdle(isIdle: boolean) {
  if (state.isIdle === isIdle) return;
  state.isIdle = isIdle;
  if (!isIdle) state.isCovered = false;
  for (const listener of listeners) listener();
}

/**
Says the photos now cover the screen (or no longer do). Told by the idle screen
once it is revealed; false whenever the screen wakes.
*/
export function setCovered(isCovered: boolean) {
  if (state.isCovered === isCovered) return;
  state.isCovered = isCovered;
  for (const listener of listeners) listener();
}

/**
Runs `run` once nothing of the page can be seen any more: when the screen goes
idle it waits for the photos to cover it, so what the run does to the page (a
sign-out drops the tiles of whoever was here) happens under them, never in
view. A screen that is not going idle (a phone, nobody enrolled) runs it at
once, and a touch that ends the idle first cancels it. Returns what cancels it.

The idle screen's own timer fires at the same moment as the caller's, in
either order, so it waits one turn to see whether the screen has gone idle.
*/
export function whenCovered(run: () => void): () => void {
  let stop: (() => void) | undefined;
  const timer = setTimeout(() => {
    if (!state.isIdle || state.isCovered) {
      run();
      return;
    }
    const listener = () => {
      if (!state.isIdle) {
        stop?.();
      } else if (state.isCovered) {
        stop?.();
        run();
      }
    };
    listeners.add(listener);
    stop = () => {
      listeners.delete(listener);
    };
  }, 0);
  return () => {
    clearTimeout(timer);
    stop?.();
  };
}

/**
Whether the screen is idle.
*/
export function useIsIdle(): boolean {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => state.isIdle,
  );
}

/**
Wakes the screen and forgets it was idle. For tests, which share one module
between them.
*/
export function resetIdle() {
  setIdle(false);
  setCovered(false);
}
