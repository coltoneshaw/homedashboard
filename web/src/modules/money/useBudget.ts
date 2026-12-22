import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

export const moneyKeys = keysFor('money');

/**
This month's budget as the server sends it to whoever is at this screen:
shares, and the amounts too when a parent is at it (never otherwise), and only the categories a parent has said they may see.
*/
export function useBudget() {
  return useQuery({
    queryKey: moneyKeys.sub('budget'),
    queryFn: () => api('GET /money/budget'),
    staleTime: 30_000,
  });
}
