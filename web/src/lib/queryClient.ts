import { QueryClient } from '@tanstack/react-query';
import type { DefaultOptions } from '@tanstack/react-query';

const MINUTE = 60_000;

/**
How long an answer is fresh and how long one nobody shows is kept.

Time is not what keeps a screen right. Every write tells its topics
(`kit.Tells`), `useChange` refetches them here and the event stream refetches
them on every other screen; a stream that drops refetches everything on its
next `hello`; midnight tells every day-bound topic. So an answer stays fresh
for five minutes, and moving between pages draws from the cache without
asking again. Kept for thirty, so a page seen a while ago still draws at once.

Some answers change with no write and no event. Their hooks say so with a
time of their own: who is on the screen (`useSession`, never fresh), a claim
being enrolled (`useClaim`), the calendar and the chime (asked every minute),
leave times, weather, news, stocks, the sun, the idle photos, the server's
health and the logs.
*/
const queryDefaults = {
  retry: 1,
  staleTime: 5 * MINUTE,
  gcTime: 30 * MINUTE,
} satisfies DefaultOptions['queries'];

/**
The app's query client.
*/
export function newQueryClient() {
  return new QueryClient({ defaultOptions: { queries: queryDefaults } });
}
