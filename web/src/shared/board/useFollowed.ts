import { useQueries } from '@tanstack/react-query';
import type { Metric } from './metric';
import { useRegistry } from './registry';

/**
The numbers a tile or a goal here may follow: every one the modules that
are on send this reader. Who sees a number is the server's to say, by the
rules the parents set in Admin; nothing is left out here. Nothing is asked
for while `isWanted` is false, and a module that cannot be reached offers none.
*/
export function useFollowable(isWanted = true): readonly Metric[] {
  const { metrics } = useRegistry();
  return useQueries({
    queries: metrics.map((source) => ({
      queryKey: source.queryKey,
      queryFn: source.read,
      enabled: isWanted,
      retry: false,
    })),
    combine: (results) => results.flatMap((result) => result.data ?? []),
  });
}

/**
Where a followed number stands, for a tile to draw: the six standings of a
linked tile, and `unlinked` for one that follows nothing (show what was typed
in). `ready` is a number to draw, fine, old (`metric.standing` says since
when) or with part of it gone; `empty` is one with nothing read yet;
`failed` is a module that could not be reached while the number was not
found; `unavailable` is a link whose number is not sent (its module is off,
what it followed was removed, or the server does not send it to this reader).
Why is a parent's to know, when the server says it: `reason`.
*/
export type Followed =
  | { state: 'loading'; isFetching: boolean; retry: () => void }
  | { state: 'failed'; error: Error; retry: () => void }
  | { state: 'unlinked' }
  | { state: 'unavailable'; reason?: 'off' | 'gone' }
  | { state: 'empty'; metric: Metric }
  | { state: 'ready'; metric: Metric };

/**
The number a followed tile is linked to, when one was sent: to name the tile
after it while it is ready or has nothing yet.
*/
export function followedMetric(followed: Followed): Metric | undefined {
  return followed.state === 'ready' || followed.state === 'empty' ? followed.metric : undefined;
}

/**
The number a tile follows, by the id kept in its settings: what a `follow`
field stored. Says which of its standings it is in.
Hand it to `WidgetTile` as `followed` and the shared states are drawn.
*/
export function useFollowed(id: string): Followed {
  const { metrics } = useRegistry();
  const isLinked = id !== '';
  return useQueries({
    queries: metrics.map((source) => ({
      queryKey: source.queryKey,
      queryFn: source.read,
      enabled: isLinked,
      retry: false,
    })),
    combine: (results): Followed => {
      if (!isLinked) return { state: 'unlinked' };
      const metric = results.flatMap((result) => result.data ?? []).find((m) => m.id === id);
      if (metric?.standing?.is === 'empty') return { state: 'empty', metric };
      if (metric) return { state: 'ready', metric };
      if (results.some((result) => result.isPending)) {
        return {
          state: 'loading',
          // Only a read that is really being fetched is asked again: a disabled one is held back
          // on purpose, and asking it would send what it waits for without it.
          isFetching: results.some(
            (result) => result.isPending && result.fetchStatus === 'fetching',
          ),
          retry: () => {
            for (const result of results) {
              if (result.isPending && result.fetchStatus === 'fetching') void result.refetch();
            }
          },
        };
      }
      const failed = results.find((result) => result.isError);
      if (failed?.error) {
        return {
          state: 'failed',
          error: failed.error,
          retry: () => {
            for (const result of results) if (result.isError) void result.refetch();
          },
        };
      }
      return { state: 'unavailable' };
    },
  });
}
