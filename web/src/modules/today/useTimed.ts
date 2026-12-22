import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor, qk } from '@/lib/queryKeys';
import type { LeaveTimes, Person, TomorrowPlan } from '@/lib/wire';

const todayKeys = keysFor('today');
const MINUTE = 60_000;

/**
Today's leave times with the people they belong to. Names and colours come
from the family the server keeps, never from a sample.
*/
export function useLeaveTimes() {
  const client = useQueryClient();
  return useQuery<{ leaveTimes: LeaveTimes['leaveTimes']; people: readonly Person[] }>({
    queryKey: todayKeys.sub('leave-times'),
    queryFn: async () => {
      const [leave, people] = await Promise.all([
        api('GET /today/leave-times'),
        client.query({
          queryKey: qk.people.list(),
          queryFn: () => api('GET /people'),
          staleTime: 30_000,
        }),
      ]);
      return { leaveTimes: leave.leaveTimes, people: people.people };
    },
    refetchInterval: MINUTE,
  });
}

/**
What tomorrow holds.
*/
export function useTomorrowPlan() {
  return useQuery<TomorrowPlan>({
    queryKey: todayKeys.sub('tomorrow'),
    queryFn: () => api('GET /today/tomorrow'),
    refetchInterval: 5 * MINUTE,
  });
}
