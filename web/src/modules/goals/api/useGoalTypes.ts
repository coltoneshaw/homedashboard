import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { goalKeys } from './goalKeys';

/**
The kinds of goal that can be made, with the frames, rhythms and drawings each allows.
*/
export function useGoalTypes() {
  return useQuery({
    queryKey: goalKeys.sub('types'),
    queryFn: () => api('GET /goal-types'),
    staleTime: 5 * 60_000,
  });
}
