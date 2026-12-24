import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { choresKeys } from './choresKeys';

/**
The trips, earliest first. `from` is the first day to read from; without it, the server's default. A parent's read.
*/
export function useChoreTrips(from?: string) {
  return useQuery({
    queryKey: choresKeys.sub('trips', from === undefined ? {} : { from }),
    queryFn: () => api('GET /chores/trips', { query: from === undefined ? {} : { from } }),
  });
}
