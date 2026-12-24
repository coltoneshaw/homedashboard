import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { moneyKeys } from './useBudget';

/**
How much waits for a parent in the budget app, as the server sends it to whoever is at this screen: counts only, and left out altogether for a reader who was not given them.
*/
export function useReview() {
  return useQuery({
    queryKey: moneyKeys.sub('review'),
    queryFn: () => api('GET /money/review'),
  });
}

/**
What is scheduled in the next two weeks, by who is paid and when. Never an amount.
*/
export function useComing() {
  return useQuery({
    queryKey: moneyKeys.sub('coming'),
    queryFn: () => api('GET /money/coming'),
  });
}
