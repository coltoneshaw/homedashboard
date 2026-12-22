import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import { goalKeys } from './goalKeys';

export type GoalSpan = NonNullable<NonNullable<Routes['GET /goal-series/{id}']['query']>['span']>;

/**
One goal read as its series: the tracks over a span (`period`, `year` or `all`).
*/
export function useGoalSeries(id: number | undefined, span: GoalSpan = 'period') {
  return useQuery({
    queryKey: goalKeys.sub('series', { id: id ?? 0, span }),
    queryFn: () => api('GET /goal-series/{id}', { path: { id: id ?? 0 }, query: { span } }),
    enabled: id !== undefined,
  });
}
