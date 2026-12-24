import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useSyncExternalStore } from 'react';
import { api } from './api';
import { isWholeAppReady } from './wholeApp';

const TRIED_KEY = 'homedashboard.reloadedFor';
const CHECK_EVERY = 5000;
const QUIET_FOR = 30_000;
const OVERDUE_AFTER = 60_000;
const ASK_AT_MOST_EVERY = 10_000;
/**
How long after a try that failed the next one waits, by how many have failed
in a row: each try can fetch the whole script (2.3 MB) over Wi-Fi, so a new
server that never serves it whole costs less and less, never more.
*/
const LONGEST_WAIT = 300_000;
const PREPARE_WAITS: readonly number[] = [15_000, 60_000, LONGEST_WAIT];

/**
Where a tap on Update is.
*/
export type UpdateStatus = 'idle' | 'getting' | 'failed';

interface State {
  /**
  The version this page is: the one the server wrote into the page it
  served, or failing that the first one heard from the server.
  */
  loaded: string | undefined;
  /**
  A different version the server has since said it runs.
  */
  seen: string | undefined;
  /**
  True once a reload has waited longer than a minute.
  */
  isOverdue: boolean;
  /**
  Where a tap on Update is: none, getting the new version down, or that try
  failed (a plain line and Try again, never a wait forever).
  */
  update: UpdateStatus;
}

/**
The version the server wrote into the page it served. Missing under the Vite
dev server, which serves its own page.
*/
function stamped(): string | undefined {
  if (typeof document === 'undefined') return undefined;
  const content = document.querySelector('meta[name="app-version"]')?.getAttribute('content');
  return content === null || content === '' ? undefined : content;
}

const store: {
  state: State;
  waitingSince: number | undefined;
  lastInput: number;
  askedAt: number | undefined;
  /**
  The version whose files have come down whole: a reload onto it is safe.
  */
  readyFor: string | undefined;
  /**
  The version being made ready now.
  */
  preparing: string | undefined;
  /**
  The version the failed tries were for, how many failed in a row, and when
  the next may start.
  */
  failedFor: string | undefined;
  failures: number;
  nextTryAt: number | undefined;
  /**
  Update was tapped before the version was ready: reload once it is.
  */
  wantsNow: boolean;
  /**
  How many writes are on their way, from the shell's query client.
  */
  writes: () => number;
} = {
  state: { loaded: stamped(), seen: undefined, isOverdue: false, update: 'idle' },
  waitingSince: undefined,
  lastInput: Date.now(),
  askedAt: undefined,
  readyFor: undefined,
  preparing: undefined,
  failedFor: undefined,
  failures: 0,
  nextTryAt: undefined,
  wantsNow: false,
  writes: () => 0,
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
  store.lastInput = Date.now();
  store.askedAt = undefined;
  store.readyFor = undefined;
  store.preparing = undefined;
  store.failedFor = undefined;
  store.failures = 0;
  store.nextTryAt = undefined;
  store.wantsNow = false;
  set({ loaded: stamped(), seen: undefined, isOverdue: false, update: 'idle' });
}

/**
Says which version the server runs. A version other than this page's means
the server was updated under an open screen.
*/
export function noteServerVersion(version: string) {
  if (version === '') return;
  if (store.state.loaded === undefined) {
    set({ ...store.state, loaded: version });
    return;
  }
  if (version === store.state.loaded) {
    store.waitingSince = undefined;
    store.wantsNow = false;
    set({ ...store.state, seen: undefined, isOverdue: false, update: 'idle' });
    return;
  }
  if (version !== store.state.seen) set({ ...store.state, seen: version, isOverdue: false });
}

/**
Asks the server which version it runs, for a screen that may have missed the
stream's word: one that slept, sat in the background or lost the network.
At most once in ten seconds; a failed ask says nothing.
*/
export async function askServerVersion() {
  const now = Date.now();
  if (store.askedAt !== undefined && now - store.askedAt < ASK_AT_MOST_EVERY) return;
  store.askedAt = now;
  try {
    const health = await api('GET /health');
    noteServerVersion(health.version);
  } catch {
    // The server is away; the stream says the version when it is back.
  }
}

/**
A version is waiting, and this page has not already reloaded for it.
*/
function isPending(s: State): s is State & { seen: string } {
  return s.seen !== undefined && tried() !== s.seen;
}

/**
Something is under way that a reload would lose: a write in flight, a dialog
(the PIN pad is one), something being arranged, or a field in use.
*/
function isBusy(writesInFlight: number): boolean {
  if (
    writesInFlight > 0 ||
    document.querySelector('[aria-modal="true"], [role="dialog"], [data-own-drag]')
  )
    return true;
  const focus = document.activeElement;
  return (
    focus instanceof HTMLInputElement ||
    focus instanceof HTMLTextAreaElement ||
    focus instanceof HTMLSelectElement ||
    (focus instanceof HTMLElement && focus.isContentEditable)
  );
}

/**
Nobody is in the middle of something, and there has been no input for 30
seconds unless nobody can see the page.
*/
function isSafe(now: number, writesInFlight: number): boolean {
  const isHidden = document.visibilityState === 'hidden';
  return (isHidden || now - store.lastInput >= QUIET_FOR) && !isBusy(writesInFlight);
}

/**
Makes the waiting version ready to reload onto (`isWholeAppReady`): the server
healthy on it twice, a few seconds apart, and its files fetched whole into the
browser's cache. A reload in the first seconds of a new server, on a shaky
network, could get the app's script cut short and leave a blank page. Until
then the page stays as it is and keeps working. One try at a time; after a
no, the next waits 15 seconds, then a minute, then five minutes each time
(`PREPARE_WAITS`), unless a tap on Update asks for one now.
*/
function prepare(version: string, isAsked = false) {
  if (store.readyFor === version || store.preparing === version) return;
  if (store.failedFor !== version) {
    store.failedFor = version;
    store.failures = 0;
    store.nextTryAt = undefined;
  }
  if (!isAsked && store.nextTryAt !== undefined && Date.now() < store.nextTryAt) return;
  store.preparing = version;
  void isWholeAppReady(version).then((isReady) => {
    if (store.preparing === version) store.preparing = undefined;
    if (store.state.seen !== version) return;
    if (!isReady) {
      if (store.wantsNow) {
        store.wantsNow = false;
        set({ ...store.state, update: 'failed' });
      }
      const wait =
        PREPARE_WAITS[Math.min(store.failures, PREPARE_WAITS.length - 1)] ?? LONGEST_WAIT;
      store.failures += 1;
      store.nextTryAt = Date.now() + wait;
      return;
    }
    store.readyFor = version;
    // Asked for with a tap, maybe minutes ago: not over a dialog, a PIN
    // entry or a field in use. Then it is left to the timer, which reloads
    // once that is over, and the button still says Getting the update.
    if (store.wantsNow && !isBusy(store.writes())) updateNow();
  });
}

function isReady(s: State): boolean {
  return s.seen !== undefined && store.readyFor === s.seen;
}

/**
Reloads this page, once for the version waiting, as soon as that version is
ready to load (`prepare`): at once if it is, or the moment it becomes so.
*/
export function updateNow() {
  const { seen } = store.state;
  if (seen !== undefined && store.readyFor !== seen) {
    store.wantsNow = true;
    if (store.state.update !== 'getting') set({ ...store.state, update: 'getting' });
    prepare(seen, true);
    return;
  }
  store.wantsNow = false;
  if (seen !== undefined) remember(seen);
  location.reload();
}

function touch() {
  store.lastInput = Date.now();
}

/**
The shell's: reloads the page by itself when the server runs a new version
and nobody is in the middle of something, once its files have come down
whole (`prepare`), and on the reader's next move to
another page (`path`, the address it is on) unless a write is in flight or a
dialog is open. Reloads at most once per version.
*/
export function useReloadOnNewVersion(path?: string) {
  const client = useQueryClient();
  const { seen } = useSyncExternalStore(subscribe, getState);
  const lastPath = useRef(path);
  useEffect(() => {
    if (path === lastPath.current) return;
    lastPath.current = path;
    // The router has already moved to the new address, so a reload opens it.
    // Busy (a write in flight, the PIN pad open), it is left to the timer.
    if (isPending(store.state) && isReady(store.state) && !isBusy(client.isMutating())) updateNow();
  }, [client, path]);
  useEffect(() => {
    store.writes = () => client.isMutating();
    return () => {
      store.writes = () => 0;
    };
  }, [client]);
  useEffect(() => {
    const events = ['pointerdown', 'keydown', 'wheel', 'input'] as const;
    for (const name of events) document.addEventListener(name, touch, { capture: true });
    return () => {
      for (const name of events) document.removeEventListener(name, touch, { capture: true });
    };
  }, []);
  useEffect(() => {
    if (seen === undefined) return;
    if (isPending(store.state)) prepare(seen);
    const check = () => {
      if (!isPending(store.state)) return;
      const now = Date.now();
      store.waitingSince ??= now;
      const writes = client.isMutating();
      if (!isReady(store.state)) prepare(store.state.seen);
      else if ((store.wantsNow && !isBusy(writes)) || isSafe(now, writes)) {
        updateNow();
        return;
      }
      if (!store.state.isOverdue && now - store.waitingSince > OVERDUE_AFTER)
        set({ ...store.state, isOverdue: true });
    };
    const timer = setInterval(check, CHECK_EVERY);
    // A page put out of sight is a good moment, and a hidden tab's timers are slowed.
    document.addEventListener('visibilitychange', check);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', check);
    };
  }, [client, seen]);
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
Whether to offer the Update button: a reload has waited over a minute.
*/
export function useIsUpdateOverdue(): boolean {
  const s = useSyncExternalStore(subscribe, getState);
  return s.isOverdue && isPending(s);
}

/**
The version this page is and the one the server last said it runs.
*/
export function useVersions(): { page: string | undefined; server: string | undefined } {
  const s = useSyncExternalStore(subscribe, getState);
  return { page: s.loaded, server: s.seen ?? s.loaded };
}

/**
Where a tap on Update is, for the Update buttons: Update, then "Getting the
update" while the new version comes down, or "Update failed" with Try again
if that try did not bring it whole within its limits.
*/
export function useUpdateStatus(): UpdateStatus {
  return useSyncExternalStore(subscribe, getState).update;
}
