import { useQueryClient } from '@tanstack/react-query';
import type { QueryCache } from '@tanstack/react-query';
import { useSyncExternalStore } from 'react';
import { ApiError } from './api';
import { useStreamDownSince } from './liveState';

/**
How long the wall may be out of step before it says so. A dropped stream that
comes back in a few seconds, or one read that fails once, is not news.
*/
const STALE_AFTER = 60_000;
const LOOK_EVERY = 5000;
const SERVER_ERROR = 500;

/**
A read that failed because the server could not answer: no answer at all, or
a 5xx. A refusal (403, 404, 423) is the server answering, and the screen
shows it; it is not a stale wall.
*/
function isUnreachable(error: unknown): boolean {
  return !(error instanceof ApiError) || error.status >= SERVER_ERROR;
}

const firstFailed = new WeakMap<object, number>();

/**
When the oldest read still failing, that someone is showing, first failed, or
nothing when none is. A read nobody is asking for now (every observer of it
disabled) is not showing anything, so it does not count.
*/
function failingSince(cache: QueryCache): number | undefined {
  let since: number | undefined;
  for (const query of cache.getAll()) {
    // A read that never had an answer goes back to pending while it tries
    // again: that is still the same failure.
    const isTrying = query.state.status === 'pending' && firstFailed.has(query);
    const isFailing =
      query.isActive() &&
      (isTrying || (query.state.status === 'error' && isUnreachable(query.state.error)));
    if (!isFailing) {
      firstFailed.delete(query);
      continue;
    }
    // A read polled every few seconds fails again and again: it counts from
    // the first failure, not the latest.
    const first = firstFailed.get(query) ?? query.state.errorUpdatedAt;
    firstFailed.set(query, first);
    since = since === undefined ? first : Math.min(since, first);
  }
  return since;
}

function useFailingSince(): number | undefined {
  const cache = useQueryClient().getQueryCache();
  return useSyncExternalStore(
    (listener) => cache.subscribe(listener),
    () => failingSince(cache),
    () => undefined,
  );
}

/**
This screen's clock, moved on every few seconds, while `isOn`. Off, it asks
for nothing and the screen is not drawn again for it.
*/
function useLooked(isOn: boolean): number {
  return useSyncExternalStore(
    (listener) => {
      if (!isOn) return () => undefined;
      const look = setInterval(listener, LOOK_EVERY);
      return () => {
        clearInterval(look);
      };
    },
    () => (isOn ? Math.floor(Date.now() / LOOK_EVERY) * LOOK_EVERY : 0),
    () => 0,
  );
}

/**
How long, in milliseconds, this wall has been out of date, once it has been
for a minute: the event stream down or quiet, or a read the server could not
answer, whichever began first. Nothing while it is in step, and nothing for
the first minute. Only a length: the screen draws "since 4:12 PM" from the
server's clock (`useNow`) minus this, so the time it names is the household's.
*/
export function useStaleFor(): number | undefined {
  const streamDown = useStreamDownSince();
  const failing = useFailingSince();
  const since =
    streamDown === undefined || failing === undefined
      ? (streamDown ?? failing)
      : Math.min(streamDown, failing);
  const now = useLooked(since !== undefined);
  if (since === undefined) return undefined;
  const length = now - since;
  return length >= STALE_AFTER ? length : undefined;
}
