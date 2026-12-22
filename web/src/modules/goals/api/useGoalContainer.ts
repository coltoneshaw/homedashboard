import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { goalKeys } from './goalKeys';

/**
One container with the containers and goals inside it.
*/
export function useGoalContainer(id: number | undefined) {
  return useQuery({
    queryKey: goalKeys.sub('container', { id: id ?? 0 }),
    queryFn: () => api('GET /goal-containers/{id}', { path: { id: id ?? 0 } }),
    enabled: id !== undefined,
  });
}
