import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

export const houseKeys = keysFor('house');

/**
The house as Home Assistant last said it. The server tells this module's
topic when its sync finds something changed, so a light switched at the wall
shows without the screen asking again.
*/
export function useHouse() {
  return useQuery({
    queryKey: houseKeys.sub('state'),
    queryFn: () => api('GET /house'),
  });
}
