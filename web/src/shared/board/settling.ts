import { notifyManager, useQueryClient } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { useSyncExternalStore } from 'react';
import { qk } from '@/lib/queryKeys';

/**
How long a screen waits at most for the new reader's answers.
*/
export const SETTLING_CAP_MS = 2000;

const sessionRoot = qk.session.all()[0];

interface Settling {
  isOn: boolean;
  listeners: Set<() => void>;
  stop?: (() => void) | undefined;
}

const held = new WeakMap<QueryClient, Settling>();

function settlingOf(client: QueryClient): Settling {
  let own = held.get(client);
  if (!own) {
    own = { isOn: false, listeners: new Set() };
    held.set(client, own);
  }
  return own;
}

function isAsking(client: QueryClient) {
  return (
    client.isFetching({
      predicate: (query) => query.queryKey[0] !== sessionRoot && query.getObserversCount() > 0,
    }) > 0
  );
}

function set(own: Settling, isOn: boolean) {
  if (own.isOn === isOn) return;
  own.isOn = isOn;
  // Told in the query cache's own queue, after the answers that were just
  // dropped: the screen draws the veil with them gone, never over them first.
  for (const listener of own.listeners) notifyManager.schedule(listener);
}

/**
The screen is settling on a new reader: what the last reader was sent is
gone, and the new reader's answers are on their way. It ends the moment every
answer being asked for has come, or failed, and never later than
`SETTLING_CAP_MS`: a slow or failed answer ends in its own tile's words, never
in a wait. Called after the answers are asked for again.
*/
export function startSettling(client: QueryClient) {
  const own = settlingOf(client);
  own.stop?.();
  if (!isAsking(client)) {
    set(own, false);
    return;
  }
  set(own, true);
  const end = () => {
    own.stop?.();
    own.stop = undefined;
    set(own, false);
  };
  const timer = setTimeout(end, SETTLING_CAP_MS);
  const unsubscribe = client.getQueryCache().subscribe(() => {
    if (!isAsking(client)) end();
  });
  own.stop = () => {
    clearTimeout(timer);
    unsubscribe();
  };
}

/**
Whether the screen is settling right now, read once and at once (the hook is told a turn later).
*/
export function isSettlingNow(client: QueryClient): boolean {
  return settlingOf(client).isOn;
}

/**
Whether the screen is settling on a new reader (`startSettling`). The shell
draws a calm veil over the board while it is.
*/
export function useIsSettling(): boolean {
  const own = settlingOf(useQueryClient());
  return useSyncExternalStore(
    (listener) => {
      own.listeners.add(listener);
      return () => {
        own.listeners.delete(listener);
      };
    },
    () => own.isOn,
  );
}
