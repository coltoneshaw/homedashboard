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
      staleTime: 30_000,
    })),
    combine: (results) => results.flatMap((result) => result.data ?? []),
  });
}

/**
The number a tile follows, by the id kept in its settings: what a `follow`
field stored. Undefined when the tile follows nothing, when what it
followed has gone (its module is off, the category was closed), or when the
server does not send it to whoever is at this screen; the tile then shows
what it would by hand.
*/
export function useFollowed(id: string): Metric | undefined {
  const metrics = useFollowable(id !== '');
  return id === '' ? undefined : metrics.find((metric) => metric.id === id);
}
