import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

export function useHealth() {
  return useQuery({
    queryKey: qk.health.all(),
    queryFn: () => api('GET /health'),
    refetchInterval: 30_000,
  });
}
