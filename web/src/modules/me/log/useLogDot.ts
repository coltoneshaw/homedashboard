import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

/**
Whether something new is in a person's log, for the tile's blue dot. It asks
for one entry only; the server sends `hasNew` to the person themselves and
to nobody else.
*/
export function useLogDot(personId: number | undefined) {
  return useQuery({
    queryKey: qk.log.sub('dot', { personId: personId ?? 0 }),
    queryFn: () => api('GET /log', { query: { personId: personId ?? 0, limit: 1 } }),
    enabled: personId !== undefined,
    select: (page) => page.hasNew,
  });
}
