import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';

/**
The outside systems, each with what a parent has set for it and whether it
is answering. Only a parent may read it.
*/
export function useIntegrations() {
  return useQuery({
    queryKey: qk.integrations.list(),
    queryFn: () => api('GET /integrations'),
    retry: false,
  });
}

/**
Sets one up: a value for each of its fields. Its secrets are not set here;
the server is started with them.
*/
export function useSetIntegration() {
  return useChange(
    'PUT /integrations/{key}',
    ({ key, settings }: { key: string; settings: Record<string, string> }) => ({
      path: { key },
      body: { settings },
    }),
  );
}

/**
Asks one whether it is answering, now.
*/
export function useCheckIntegration() {
  return useChange('POST /integrations/{key}/check', (key: string) => ({ path: { key } }));
}
