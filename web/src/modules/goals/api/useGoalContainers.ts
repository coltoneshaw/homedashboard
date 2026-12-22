import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import { goalKeys } from './goalKeys';

export type GoalContainerState = NonNullable<
  NonNullable<Routes['GET /goal-containers']['query']>['state']
>;

/**
The containers goals sit in, each with its roll-up. Live ones unless asked for others.
*/
export function useGoalContainers(state: GoalContainerState = 'live') {
  return useQuery({
    queryKey: goalKeys.sub('containers', { state }),
    queryFn: () => api('GET /goal-containers', { query: { state } }),
  });
}
