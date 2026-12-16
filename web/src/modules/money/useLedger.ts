import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { moneyKeys } from './useBudget';

/**
What is scheduled in the next two weeks, as the server sends it to whoever
is at this screen: nothing unless a parent has given them Transactions and
bills.
*/
export function useComing() {
  return useQuery({
    queryKey: moneyKeys.sub('coming'),
    queryFn: () => api('GET /money/coming'),
    staleTime: 60_000,
  });
}

/**
How much waits for a parent in the budget app, as counts.
*/
export function useReview() {
  return useQuery({
    queryKey: moneyKeys.sub('review'),
    queryFn: () => api('GET /money/review'),
    staleTime: 60_000,
  });
}
