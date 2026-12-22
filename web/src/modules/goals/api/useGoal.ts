import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { goalKeys } from './goalKeys';

/**
One goal with its why, steps and people.
*/
export function useGoal(id: number | undefined) {
  return useQuery({
    queryKey: goalKeys.detail(id ?? 0),
    queryFn: () => api('GET /goals/{id}', { path: { id: id ?? 0 } }),
    enabled: id !== undefined,
  });
}
