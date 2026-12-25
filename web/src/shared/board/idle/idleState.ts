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
The longest a due run waits for the photos to cover the screen.
*/
export const COVER_LIMIT_MS = 2000;

/**
Runs `run`, which is due now (a timed sign-out), once the photos cover the
screen, so what it does to the page happens under them and never in view. It is
never later or weaker than running it at once, and nothing cancels it: it runs
on the first of these. The photos cover the screen. Any touch or key (before
anything else hears it). The screen is no longer idle. The caller going away
(`flush`). The limit. And with no idle screen coming (a phone, nobody enrolled,
photos off, an empty or failed album: the screen is not idle one turn later) at
once. The idle screen's own timer fires at the same moment as the caller's, in
either order, so it looks one turn later to see whether the screen has gone idle.
Returns `flush`: run it now, once.
*/
export function whenCovered(run: () => void): () => void {
  let isDone = false;
  let stop: (() => void) | undefined;
  const finish = () => {
    if (isDone) return;
    isDone = true;
    stop?.();
    clearTimeout(first);
    run();
  };
  const first = setTimeout(() => {
    if (!state.isIdle || state.isCovered) {
      finish();
      return;
    }
    const listener = () => {
      if (!state.isIdle || state.isCovered) finish();
    };
    const limit = setTimeout(finish, COVER_LIMIT_MS);
    listeners.add(listener);
    const touches = ['pointerdown', 'keydown'] as const;
    for (const touch of touches) document.addEventListener(touch, finish, { capture: true });
    stop = () => {
      clearTimeout(limit);
      listeners.delete(listener);
      for (const touch of touches) document.removeEventListener(touch, finish, { capture: true });
    };
  }, 0);
  return finish;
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
