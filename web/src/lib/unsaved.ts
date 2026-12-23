import { useSyncExternalStore } from 'react';

/**
Forms on the screen with text nobody has saved yet. The shell reads it so a
wall does not forget who is here, or go to its photos, under someone's
half-typed words; only for so long (the shell's own cap).
*/
const holds = new Set<symbol>();
const listeners = new Set<() => void>();

function tell() {
  for (const listener of listeners) listener();
}

/**
Says a form has unsaved text, until the returned call lets go (it is saved,
cleared or gone). Each hold lets go once, however often it is called.
*/
export function holdUnsaved(): () => void {
  const hold = Symbol('unsaved');
  holds.add(hold);
  tell();
  return () => {
    if (holds.delete(hold)) tell();
  };
}

/**
Whether any form on the screen has unsaved text.
*/
export function useIsUnsaved(): boolean {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => holds.size > 0,
  );
}
