import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { choresKeys } from './choresKeys';

/**
One week of who is away and who does which job, for the Travel page's strip. `from` is any day of the week; the server snaps it to the Monday. A parent's read.
*/
export function useChoreTripWeek(from: string) {
  return useQuery({
    queryKey: choresKeys.sub('trip-week', { from }),
    queryFn: () => api('GET /chores/trips/week', { query: { from } }),
  });
}
