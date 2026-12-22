import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import { goalKeys } from './goalKeys';

export type AllGoalEntriesQuery = NonNullable<Routes['GET /goal-entries']['query']>;

/**
What was logged across every goal, for a span of days or one person.
*/
export function useAllGoalEntries(query: AllGoalEntriesQuery = {}) {
  return useQuery({
    queryKey: goalKeys.sub('all-entries', query),
    queryFn: () => api('GET /goal-entries', { query }),
  });
}
