import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

/**
The star rules: starting stars for a weekly and a monthly job, and the spin cost.
*/
export function useStarRules() {
  return useQuery({
    queryKey: qk.stars.sub('rules'),
    queryFn: () => api('GET /stars/rules'),
  });
}
