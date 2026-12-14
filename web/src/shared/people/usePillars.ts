import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PillarList } from '@/lib/wire';

/**
The pillars goals hang from, in sort order.
*/
export function usePillars() {
  return useQuery({
    queryKey: qk.pillars.list(),
    queryFn: () => apiJson<PillarList>('GET', '/pillars'),
    select: (list) => list.pillars,
  });
}
