import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { addDays } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('meals');

/**
How many days the wall's week holds: tonight and the six after it.
*/
export const WEEK_DAYS = 7;

/**
The week's dinners from `from` on, one entry for every day, planned or not.
Meant to be read with `from` as tonight.
*/
export function usePlan(from: Day) {
  const query = { from, to: addDays(from, WEEK_DAYS - 1) };
  return useQuery({
    queryKey: keys.sub('plan', query),
    queryFn: () => api('GET /meals/plan', { query }),
    select: (plan) => plan.days,
  });
}
