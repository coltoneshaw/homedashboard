import { useSyncExternalStore } from 'react';
import { isLockHeld, throughLock } from './lock';

const resets = new Set<() => void>();

/**
Puts every sample store back to how it starts. The test setup runs it
after each test, so what one test ticks never reaches the next.
*/
export function resetSampleStores() {
  for (const reset of resets) reset();
}

/**
State a drafted screen shares between its tiles until its endpoints exist:
it lasts while the app is open and starts again on reload. A module keeps
one of these in a store file and exposes it through a named hook.
*/
export function createSampleStore<Value>(starting: Value) {
  const state = { value: starting };
  const listeners = new Set<() => void>();
  const put = (next: Value) => {
    state.value = next;
    for (const listener of listeners) listener();
  };
  // A change someone makes at the screen. On a locked screen it waits for a
  // parent's PIN, as a change sent to the server would.
  const change = (update: (previous: Value) => Value) => {
    if (!isLockHeld()) {
      put(update(state.value));
      return;
    }
    void throughLock(() => {
      put(update(state.value));
      return Promise.resolve();
    });
  };
  const subscribe = (listener: () => void) => {
    listeners.add(listener);
    return () => {
      listeners.delete(listener);
    };
  };
  const get = () => state.value;
  resets.add(() => {
    put(starting);
  });
  return {
    get,
    set: (next: Value) => {
      change(() => next);
    },
    change,
    useValue: () => useSyncExternalStore(subscribe, get),
  };
}
