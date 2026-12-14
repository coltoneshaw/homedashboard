import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Health } from '@/lib/wire';

/**
The API's health, asked for every 30 seconds.
*/
export function useHealth() {
  return useQuery({
    queryKey: qk.health.all(),
    queryFn: () => apiJson<Health>('GET', '/health'),
    refetchInterval: 30_000,
  });
}
