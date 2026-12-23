import { useEffect, useSyncExternalStore } from 'react';

const state = { open: 0 };
const listeners = new Set<() => void>();

function change(by: number) {
  state.open += by;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Counts the dialogs open that sit above the others (a PIN pad). While one is
open, a dialog beneath it ignores Escape, so the key puts the pad away and
leaves the dialog under it open and unchanged.
*/
export function useIsAboveDialogOpen(): boolean {
  return useSyncExternalStore(
    subscribe,
    () => state.open > 0,
    () => false,
  );
}

/**
Says that this dialog is one of those, while `isOpen`.
*/
export function useAnnounceAbove(isOpen: boolean) {
  useEffect(() => {
    if (!isOpen) return;
    change(1);
    return () => {
      change(-1);
    };
  }, [isOpen]);
}
