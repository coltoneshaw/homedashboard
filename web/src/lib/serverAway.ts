import { notifyManager, onlineManager, useQueryClient } from '@tanstack/react-query';
import type { Query } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { ApiError } from './api';

/**
How long a first answer may take before the screen says it cannot reach the server.
*/
export const SAY_AFTER = 5000;

/**
How often a read that could not reach the server is asked again: React Query
asks again on reconnect, but weak Wi-Fi may never drop. A read that hangs
fails by itself after `ANSWER_WITHIN` (`lib/api`) and is asked again here.
*/
export const ASK_AGAIN_EVERY = 15_000;

/**
An error that may pass by itself: nothing answered (the browser's own
TypeError, or 0), or what stands in front of the server could not reach it
(502, 504). Any other answer is the server's own and is shown: a 503 is the
server saying a part of it is down, as /health does.
*/
const PASSING = new Set([0, 502, 504]);

export function canPass(error: unknown): boolean {
  return error instanceof TypeError || (error instanceof ApiError && PASSING.has(error.status));
}

function isOnScreen(query: Query): boolean {
  return query.getObserversCount() > 0;
}

function isWaiting(query: Query): boolean {
  return query.state.status === 'pending' && query.state.fetchStatus === 'fetching';
}

function isStuck(query: Query): boolean {
  return query.state.status === 'error' && canPass(query.state.error);
}

/**
Whether the screen cannot reach the server: offline, a read on screen paused,
a first answer waited for past `SAY_AFTER`, or a read that failed in a way
that may pass. While it holds, the reads that failed are asked again every
`ASK_AGAIN_EVERY`. A shell calls it once and says it once; a page and a tile
stay quiet and keep what they last showed.
*/
export function useIsServerAway(): boolean {
  const client = useQueryClient();
  const [isAway, setIsAway] = useState(false);
  useEffect(() => {
    const cache = client.getQueryCache();
    const timers = new Map<string, ReturnType<typeof setTimeout>>();
    const waitedLong = new Set<string>();
    const look = () => {
      const shown = cache.getAll().filter((query) => isOnScreen(query));
      const waiting = new Set(shown.filter((query) => isWaiting(query)).map((q) => q.queryHash));
      for (const [hash, timer] of timers) {
        if (waiting.has(hash)) continue;
        clearTimeout(timer);
        timers.delete(hash);
        waitedLong.delete(hash);
      }
      for (const hash of waiting) {
        if (timers.has(hash)) continue;
        const timer = setTimeout(() => {
          waitedLong.add(hash);
          look();
        }, SAY_AFTER);
        timers.set(hash, timer);
      }
      const isFailing = shown.some(
        (query) => query.state.fetchStatus === 'paused' || isStuck(query),
      );
      setIsAway(!onlineManager.isOnline() || isFailing || waitedLong.size > 0);
    };
    look();
    // Told after the render that changed the cache, never during it.
    const stopCache = cache.subscribe(() => {
      notifyManager.schedule(look);
    });
    const stopOnline = onlineManager.subscribe(look);
    const asking = setInterval(() => {
      void client.refetchQueries({
        predicate: (query) =>
          isOnScreen(query) && isStuck(query) && query.state.fetchStatus === 'idle',
      });
    }, ASK_AGAIN_EVERY);
    return () => {
      stopCache();
      stopOnline();
      clearInterval(asking);
      for (const timer of timers.values()) clearTimeout(timer);
    };
  }, [client]);
  return isAway;
}
