import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import { goalKeys } from './goalKeys';

export type GoalEntriesQuery = NonNullable<Routes['GET /goals/{id}/entries']['query']>;

/**
What was logged against one goal, optionally for one track or a span of days.
*/
export function useGoalEntries(id: number | undefined, query: GoalEntriesQuery = {}) {
  return useQuery({
    queryKey: goalKeys.sub('entries', { id: id ?? 0, ...query }),
    queryFn: () => api('GET /goals/{id}/entries', { path: { id: id ?? 0 }, query }),
    enabled: id !== undefined,
  });
}
