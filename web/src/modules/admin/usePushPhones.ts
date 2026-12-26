import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';

/**
The phones that get notices, and what the server still needs before any can.
*/
export function usePushPhones() {
  return useQuery({
    queryKey: qk.push.list(),
    queryFn: () => api('GET /push/subscriptions'),
    retry: false,
  });
}

/**
Stops notices to one phone. Its person can turn them on there again.
*/
export function useRemovePushPhone() {
  return useChange('DELETE /push/subscriptions/{id}', (id: number) => ({ path: { id } }));
}
