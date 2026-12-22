import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

/**
The star ledger, newest first. `limit` caps the rows.
*/
export function useStarLedger(limit?: number) {
  return useQuery({
    queryKey: qk.stars.sub('ledger', limit === undefined ? {} : { limit }),
    queryFn: () => api('GET /stars/ledger', { query: limit === undefined ? {} : { limit } }),
  });
}
