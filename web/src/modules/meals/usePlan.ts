import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { weekOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('meals');

/**
The household's week, Monday to Sunday, that holds `today`: one entry for every
day, planned or not. Every Meals screen reads this one answer.
*/
export function usePlan(today: Day) {
  const days = weekOf(today);
  const query = { from: days[0] ?? today, to: days[6] ?? today };
  return useQuery({
    queryKey: keys.sub('plan', query),
    queryFn: () => api('GET /meals/plan', { query }),
    select: (plan) => plan.days,
  });
}
