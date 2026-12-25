import { useSyncExternalStore } from 'react';

const KEY = 'home.chimes.got';
const KEEP = 50;

function load(): readonly string[] {
  try {
    const raw: unknown = JSON.parse(localStorage.getItem(KEY) ?? 'null');
    return Array.isArray(raw)
      ? (raw as unknown[]).filter((each): each is string => typeof each === 'string')
      : [];
  } catch {
    return [];
  }
}

// One copy for the whole page: the bell and the sound host read the same list.
const store: { got?: readonly string[] } = {};
const listeners = new Set<() => void>();

function current(): readonly string[] {
  store.got ??= load();
  return store.got;
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function markGot(key: string) {
  const next = [...current().filter((each) => each !== key), key].slice(-KEEP);
  store.got = next;
  try {
    localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    // The card stays down until the page is reloaded.
  }
  for (const listener of listeners) listener();
}

/**
The chimes someone pressed Got it on, kept in this browser so the card does
not come back after a reload. One list is shared by every caller, so Got it in
the bell reaches the sound too. Never throws; storage that is full or off just
means the card can return on a reload.
*/
export function useGotChimes() {
  const list = useSyncExternalStore(subscribe, current, current);
  return { isGot: (key: string) => list.includes(key), markGot };
}
