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
One system's fetch log: its latest attempts, newest first. Read only while
someone has it open.
*/
export function useIntegrationRuns(key: string | undefined) {
  return useQuery({
    queryKey: qk.integrations.sub('runs', { key: key ?? '' }),
    queryFn: () => api('GET /integrations/{key}/runs', { path: { key: key ?? '' } }),
    enabled: key !== undefined,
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

/**
Reads from one now, without waiting for its timer.
*/
export function useSyncIntegration() {
  return useChange('POST /integrations/{key}/sync', (key: string) => ({ path: { key } }));
}

/**
Begins connecting the signed-in parent's own account: the answer is where
to send them.
*/
export function useAuthorizeIntegration() {
  return useChange('POST /integrations/{key}/authorize', (key: string) => ({ path: { key } }));
}

/**
Forgets a parent's connection, and the permission they gave with it.
*/
export function useDisconnectIntegration() {
  return useChange(
    'DELETE /integrations/{key}/accounts/{personId}',
    ({ key, personId }: { key: string; personId: number }) => ({ path: { key, personId } }),
  );
}
