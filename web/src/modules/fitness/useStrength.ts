import { queryOptions, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { fitnessKeys } from './useFitnessWeek';

/**
Each lift's best and latest weight, for every parent the reader is sent.
*/
export function strengthQuery() {
  return queryOptions({
    queryKey: fitnessKeys.sub('strength'),
    queryFn: () => api('GET /fitness/strength'),
  });
}

/**
The lifts, read once for every Lifts tile on the screen.
*/
export function useStrength() {
  return useQuery(strengthQuery());
}
