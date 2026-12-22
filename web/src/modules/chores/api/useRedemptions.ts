import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { choresKeys } from './choresKeys';

/**
What the family has bought or spun for, newest first. `limit` caps the rows.
*/
export function useRedemptions(limit?: number) {
  return useQuery({
    queryKey: choresKeys.sub('redemptions', limit === undefined ? {} : { limit }),
    queryFn: () => api('GET /rewards/redemptions', { query: limit === undefined ? {} : { limit } }),
  });
}
