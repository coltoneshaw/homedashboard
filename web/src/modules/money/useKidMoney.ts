import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { moneyKeys } from './useBudget';

/**
What the server sends a kid on their Money screen: their own goal, their own
spending money and the family's goals, as shares, counts and words. Every kid
tile reads this one answer, so it is fetched once. What the server sent is
drawn as it came: the screen never hides or filters any of it.
*/
export function useKidMoney() {
  return useQuery({
    queryKey: moneyKeys.sub('kid'),
    queryFn: () => api('GET /money/kid'),
    staleTime: 30_000,
  });
}
