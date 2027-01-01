import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { moneyKeys } from './useBudget';

/**
One budget category as a parent sees it: what is left, and what was spent of
its limit or saved toward its target. Takes the budget app's own id.
*/
export function useMoneyCategory(reference: string) {
  return useQuery({
    queryKey: moneyKeys.detail(reference),
    queryFn: () => api('GET /money/categories/{ref}', { path: { ref: reference } }),
    enabled: reference !== '',
    retry: false,
  });
}
