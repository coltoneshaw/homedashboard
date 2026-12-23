import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

/**
The root is `today`, the topic a calendar or dinner write tells, so a change
to either makes this day stale (`kit.Tells`); the key is never named by hand.
*/
const todayKeys = keysFor('today');

/**
One person's day as the server sends it to this reader: what is on their
calendar and the family's, and tonight's dinner.
*/
export function usePersonDay(personId: number) {
  return useQuery({
    queryKey: todayKeys.sub('day', { personId }),
    queryFn: () => api('GET /today/day', { query: { personId } }),
  });
}
