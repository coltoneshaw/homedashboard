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
What a choice field of one system can be set to, asked of the system itself
while its settings are open.
*/
export function useIntegrationChoices(key: string, field: string | undefined) {
  return useQuery({
    queryKey: qk.integrations.sub('choices', { key, field: field ?? '' }),
    queryFn: () =>
      api('GET /integrations/{key}/fields/{field}/choices', {
        path: { key, field: field ?? '' },
      }),
    enabled: field !== undefined,
    retry: false,
  });
}

/**
What is inside one thing a system has brought in: a calendar's events.
Asked for while it is open.
*/
export function useIntegrationHeld(key: string, id: string | undefined) {
  return useQuery({
    queryKey: qk.integrations.sub('held', { key, id: id ?? '' }),
    queryFn: () => api('GET /integrations/{key}/holds/{id}', { path: { key, id: id ?? '' } }),
    enabled: id !== undefined,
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
Begins connecting an account for one of the family: the answer is where to
send the browser. Whoever signs in there is the one giving the permission.
*/
export function useAuthorizeIntegration() {
  return useChange(
    'POST /integrations/{key}/authorize',
    ({ key, personId }: { key: string; personId: number }) => ({
      path: { key },
      body: { personId },
    }),
  );
}

/**
Forgets a person's connection, and the permission they gave with it.
*/
export function useDisconnectIntegration() {
  return useChange(
    'DELETE /integrations/{key}/accounts/{personId}',
    ({ key, personId }: { key: string; personId: number }) => ({ path: { key, personId } }),
  );
}
