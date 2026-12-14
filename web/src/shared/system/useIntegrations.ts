import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { IntegrationList } from '@/lib/wire';

/**
The outside systems the dashboard can be connected to, and whether each is.
*/
export function useIntegrations() {
  return useQuery({
    queryKey: qk.integrations.all(),
    queryFn: () => apiJson<IntegrationList>('GET', '/integrations'),
    select: (list) => list.integrations,
  });
}
