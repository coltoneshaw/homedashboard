import { useSyncExternalStore } from 'react';
import type { Session } from '@/lib/wire';

/**
A sign-out on its way that the server has not confirmed yet (`useLeaveForSure`).
While it is, the screen acts as if nobody were signed in: the session reads
as the device alone, and a wall keeps its photos up.
*/
const state = { isLeaving: false };
const listeners = new Set<() => void>();

/**
Says a sign-out is on its way, or that it is done.
*/
export function setLeaving(isLeaving: boolean) {
  if (state.isLeaving === isLeaving) return;
  state.isLeaving = isLeaving;
  for (const listener of listeners) listener();
}

/**
Whether a sign-out is on its way.
*/
export function useIsLeaving(): boolean {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => state.isLeaving,
  );
}

/**
The session as the screen should act on it: nobody signed in while a sign-out
is on its way, whatever the server still says.
*/
export function asLeft(session: Session): Session {
  if (session.kind !== 'pin') return session;
  const { personId: _person, role: _role, pinExpiresAt: _expires, ...device } = session;
  return { ...device, kind: 'device', canAdmin: false };
}

/**
Forgets a sign-out on its way. For tests, which share one module between
them.
*/
export function resetLeaving() {
  setLeaving(false);
}
