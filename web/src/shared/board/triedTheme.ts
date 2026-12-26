import { useSyncExternalStore } from 'react';
import type { WallPreset } from '@/shared/ds';

/*
 * The theme this screen is trying. It lives in memory only: nothing is
 * saved, nothing goes to the server, and a reload forgets it.
 */
const held: { tried: WallPreset | undefined } = { tried: undefined };
const listeners = new Set<() => void>();

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
};

/**
Try a theme on this screen only, or pass `undefined` to go back.
*/
export function tryTheme(preset: WallPreset | undefined): void {
  held.tried = preset;
  for (const listener of listeners) listener();
}

/**
The theme this screen is trying, if any.
*/
export function useTriedTheme(): WallPreset | undefined {
  return useSyncExternalStore(
    subscribe,
    () => held.tried,
    () => undefined,
  );
}
