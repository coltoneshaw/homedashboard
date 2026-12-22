import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

/**
The family's star bank: balance, the spin cost and the latest star lights.
*/
export function useStarBank() {
  return useQuery({
    queryKey: qk.stars.all(),
    queryFn: () => api('GET /stars'),
  });
}
