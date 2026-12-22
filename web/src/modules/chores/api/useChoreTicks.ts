import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { choresKeys } from './choresKeys';

export interface ChoreTickRange {
  from?: string;
  to?: string;
}

/**
The jobs that were done between two days, for a parent's done list. Without a range, the server's default.
*/
export function useChoreTicks(range: ChoreTickRange = {}) {
  return useQuery({
    queryKey: choresKeys.sub('ticks', { ...range }),
    queryFn: () => api('GET /chores/ticks', { query: range }),
  });
}
