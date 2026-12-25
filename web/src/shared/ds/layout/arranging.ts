import { useSyncExternalStore } from 'react';

/**
Whether a board on the screen is being arranged, for the parts of the screen
around it: the dock goes quiet while it is (no My page, no Done to sign out
by mistake). A count, so two boards arranging at once both hold it.
*/
const held = { count: 0 };
const listeners = new Set<() => void>();

function tell() {
  for (const listener of listeners) listener();
}

/**
Marks the screen as arranging until the returned release is called: what the
arrange pill does while it is on the screen.
*/
export function holdArranging(): () => void {
  held.count += 1;
  tell();
  let isHeld = true;
  return () => {
    if (!isHeld) return;
    isHeld = false;
    held.count -= 1;
    tell();
  };
}

/**
True while a board on this screen is being arranged.
*/
export function useIsArranging(): boolean {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => held.count > 0,
  );
}
