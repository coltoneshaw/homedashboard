import { useSyncExternalStore } from 'react';

/**
Whether the screen is idle, held outside any one shell: a wall that goes idle
in Admin and moves to Today under its photos keeps them up, as the new
page's `IdleHost` reads the same answer.
*/
const state = { isIdle: false };
const listeners = new Set<() => void>();

/**
Says the screen is idle, or woken.
*/
export function setIdle(isIdle: boolean) {
  if (state.isIdle === isIdle) return;
  state.isIdle = isIdle;
  for (const listener of listeners) listener();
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
}
