import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

const goals = keysFor('goals');

/**
The goals the reader may see, to link to a project. The same read as the
goals module's own list, so the two share one answer.
*/
export function useGoalChoices() {
  return useQuery({
    queryKey: goals.list({}),
    queryFn: () => api('GET /goals', { query: {} }),
    select: (answer) => answer.goals,
  });
}
