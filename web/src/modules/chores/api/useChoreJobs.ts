import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { choresKeys } from './choresKeys';

/**
The active jobs in order, for a parent's Admin and the trip sheet.
*/
export function useChoreJobs() {
  return useQuery({
    queryKey: choresKeys.sub('jobs'),
    queryFn: () => api('GET /chores/jobs'),
  });
}
