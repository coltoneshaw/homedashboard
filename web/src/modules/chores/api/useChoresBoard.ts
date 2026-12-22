import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { choresKeys } from './choresKeys';

/**
The chores board: each person's jobs, stars and place, the jobs up for grabs and the week's days. `date` is a day to read it for; without it, today.
*/
export function useChoresBoard(date?: string) {
  return useQuery({
    queryKey: choresKeys.sub('board', date === undefined ? {} : { date }),
    queryFn: () => api('GET /chores', { query: date === undefined ? {} : { date } }),
  });
}
