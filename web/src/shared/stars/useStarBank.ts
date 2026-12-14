import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { StarBank } from '@/lib/wire';

/**
The family's star bank: the balance, how far to a spin, and the lit stars in
the colours of whoever earned them.
*/
export function useStarBank() {
  return useQuery({
    queryKey: qk.stars.all(),
    queryFn: () => apiJson<StarBank>('GET', '/stars'),
  });
}
