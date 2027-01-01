import { useSyncExternalStore } from 'react';

/**
The entry each number last logged on this screen, so Undo shows on the goal
wherever it is drawn, whether the tile's button or the dock's + logged it.
Keyed by goal and track. Held on the screen only: a reload forgets it.
*/
const held = new Map<string, number>();
const listeners = new Set<() => void>();

function keyOf(goalId: number, trackId: number): string {
  return `${String(goalId)}.${String(trackId)}`;
}

function tell() {
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Remember the entry a number just logged, or forget it with undefined.
*/
export function setLastLogged(goalId: number, trackId: number, entryId: number | undefined) {
  const key = keyOf(goalId, trackId);
  if (entryId === undefined) held.delete(key);
  else held.set(key, entryId);
  tell();
}

/**
The entry a number last logged here, until it is undone or logged again.
*/
export function useLastLogged(goalId: number, trackId: number): number | undefined {
  const key = keyOf(goalId, trackId);
  return useSyncExternalStore(
    subscribe,
    () => held.get(key),
    () => undefined,
  );
}
