import { useEffect, useSyncExternalStore } from 'react';

const TRIED_KEY = 'homedashboard.reloadedFor';
const CHECK_EVERY = 5000;
const QUIET_FOR = 30_000;
const OVERDUE_AFTER = 5 * 60_000;

interface State {
  /**
  The version this page first heard of from the server.
  */
  loaded: string | undefined;
  /**
  A different version the server has since said it runs.
  */
  seen: string | undefined;
  /**
  True once a reload has waited longer than five minutes.
  */
  isOverdue: boolean;
}

const store: { state: State; waitingSince: number | undefined } = {
  state: { loaded: undefined, seen: undefined, isOverdue: false },
  waitingSince: undefined,
};
const listeners = new Set<() => void>();

function set(next: State) {
  store.state = next;
  for (const listener of listeners) listener();
}

function tried(): string | undefined {
  try {
    return sessionStorage.getItem(TRIED_KEY) ?? undefined;
  } catch {
    return undefined;
  }
}

function remember(version: string) {
  try {
    sessionStorage.setItem(TRIED_KEY, version);
  } catch {
    // No storage: the page is still reloaded at most once per mount of this hook.
  }
}

/**
Forgets everything. For tests.
*/
export function resetNewVersion() {
  store.waitingSince = undefined;
  set({ loaded: undefined, seen: undefined, isOverdue: false });
}

/**
Says which version the server runs. The first one heard is this page's own;
a later one that differs means the server was updated under an open screen.
*/
export function noteServerVersion(version: string) {
  if (version === '') return;
  if (store.state.loaded === undefined) {
    set({ ...store.state, loaded: version });
    return;
  }
  if (version === store.state.loaded) {
    store.waitingSince = undefined;
    set({ ...store.state, seen: undefined, isOverdue: false });
    return;
  }
  if (version !== store.state.seen) set({ ...store.state, seen: version, isOverdue: false });
}

/**
A version is waiting, and this page has not already reloaded for it.
*/
function isPending(s: State): s is State & { seen: string } {
  return s.seen !== undefined && tried() !== s.seen;
}

function isSafe(lastInput: number, now: number): boolean {
  if (
    now - lastInput < QUIET_FOR ||
    document.querySelector('[aria-modal="true"], [role="dialog"], [data-own-drag]')
  )
    return false;
  const focus = document.activeElement;
  return !(
    focus instanceof HTMLInputElement ||
    focus instanceof HTMLTextAreaElement ||
    focus instanceof HTMLSelectElement ||
    (focus instanceof HTMLElement && focus.isContentEditable)
  );
}

/**
Reloads this page now, once for the version waiting.
*/
export function updateNow() {
  if (store.state.seen !== undefined) remember(store.state.seen);
  location.reload();
}

/**
The shell's: reloads the page by itself when the server runs a new version
and nobody is in the middle of something. Reloads at most once per version.
*/
export function useReloadOnNewVersion() {
  const { seen } = useSyncExternalStore(subscribe, getState);
  useEffect(() => {
    let lastInput = Date.now();
    const touch = () => {
      lastInput = Date.now();
    };
    const events = ['pointerdown', 'keydown', 'wheel', 'input'] as const;
    for (const name of events) document.addEventListener(name, touch, { capture: true });
    const timer = setInterval(() => {
      if (!isPending(store.state)) return;
      const now = Date.now();
      store.waitingSince ??= now;
      if (isSafe(lastInput, now)) {
        updateNow();
        return;
      }
      if (!store.state.isOverdue && now - store.waitingSince > OVERDUE_AFTER)
        set({ ...store.state, isOverdue: true });
    }, CHECK_EVERY);
    return () => {
      clearInterval(timer);
      for (const name of events) document.removeEventListener(name, touch, { capture: true });
    };
  }, [seen]);
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getState() {
  return store.state;
}

/**
Whether to offer the Update button: a reload has waited over five minutes.
*/
export function useIsUpdateOverdue(): boolean {
  const s = useSyncExternalStore(subscribe, getState);
  return s.isOverdue && isPending(s);
}
