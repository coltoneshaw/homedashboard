import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import { goalKeys } from './goalKeys';

export type GoalListQuery = NonNullable<Routes['GET /goals']['query']>;

/**
The goals a reader may see, with their roll-up, narrowed by container, person, state or span.
*/
export function useGoalList(query: GoalListQuery = {}) {
  return useQuery({
    queryKey: goalKeys.list(query),
    queryFn: () => api('GET /goals', { query }),
  });
}
