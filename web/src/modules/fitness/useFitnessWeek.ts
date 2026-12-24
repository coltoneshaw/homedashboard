import { queryOptions, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

export const fitnessKeys = keysFor('fitness');

/**
This week's training for each parent the reader is sent. The server decides
who: a reader who may see nobody gets no people and `isKept`.
*/
export function weekQuery() {
  return queryOptions({
    queryKey: fitnessKeys.sub('week'),
    queryFn: () => api('GET /fitness/week'),
  });
}

/**
The week, read once for every Fitness tile on the screen.
*/
export function useFitnessWeek() {
  return useQuery(weekQuery());
}
