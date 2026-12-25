import { useSyncExternalStore } from 'react';

/**
Whether Read to me is on, held outside any one screen: each page draws its own `Screen`, and the
mode stays on from page to page (and through a sheet) until the button is pressed again. It
belongs to what the screen was when it went on (see `startedAt`).
*/
const state: { isOn: boolean; startedAt: string } = { isOn: false, startedAt: '' };
const listeners = new Set<() => void>();

/**
Turns Read to me on for `startedAt` (who is here, and whether the screen is idle), or off.
*/
export function setReadingOn(isOn: boolean, startedAt = '') {
  if (state.isOn === isOn && state.startedAt === startedAt) return;
  state.isOn = isOn;
  state.startedAt = startedAt;
  for (const listener of listeners) listener();
}

/**
Turns the mode off when the screen is no longer what it was when it went on, so coming back to
that state (waking from idle) does not find it on again.
*/
export function endReadingUnlessAt(here: string) {
  if (state.isOn && state.startedAt !== here) setReadingOn(false);
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Whether Read to me is on for the screen as it is now (`here`): turned off by anything that changes it.
*/
export function useIsReadingOn(here: string): boolean {
  return useSyncExternalStore(
    subscribe,
    () => state.isOn && state.startedAt === here,
    () => false,
  );
}
