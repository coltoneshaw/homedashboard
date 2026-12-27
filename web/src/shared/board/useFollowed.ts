import type { OutputAsk } from '@/lib/wire';
import type { Metric } from './metric';
import { useOutput } from './useOutputs';

/**
Where a followed number stands, for a tile to draw: the five standings of a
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
The number a tile follows, by what its settings keep: the output it asks for,
read with every other ask on the screen in one request. A link saved as words
(`money.flow`) is asked for by that key with nothing picked: the server still
answers the old links. Says which of its standings it is in.
Hand it to `WidgetTile` as `followed` and the shared states are drawn.
*/
export function useFollowed(follow: string | OutputAsk): Followed {
  const ask = typeof follow === 'string' ? { key: follow } : follow;
  return useOutput(ask.key === '' ? undefined : ask);
}
