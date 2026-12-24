import { useInfiniteQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PersonLog } from '@/lib/wire';

/**
How many entries one page holds: the Log sheet asks for more with its More button.
*/
const PAGE = 30;

/**
A person's log, newest first, a page at a time: the next page is what came
before the last entry read. What the server tells `log` makes it stale.
*/
export function useLog(personId: number) {
  return useInfiniteQuery({
    queryKey: qk.log.list({ personId, limit: PAGE }),
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam }): Promise<PersonLog> =>
      api('GET /log', {
        query: { personId, limit: PAGE, ...(pageParam !== undefined && { before: pageParam }) },
      }),
    getNextPageParam: (last) => (last.more ? last.entries.at(-1)?.id : undefined),
  });
}
