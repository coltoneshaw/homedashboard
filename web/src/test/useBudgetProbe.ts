import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';

/*
Reads the budget the way a Money tile does, for a test that watches it fetched again.
*/
export function useBudgetProbe() {
  return useQuery({ queryKey: ['money', 'budget'], queryFn: () => api('GET /money/budget') });
}
