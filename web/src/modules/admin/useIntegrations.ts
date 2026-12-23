import { useQueries, useQuery } from '@tanstack/react-query';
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
    // Never fresh: asked of the outside system, which tells nobody when it changes.
    staleTime: 0,
  });
}

/**
What each choice field of one system can be set to, asked while its settings
are open: one list per field, each with its own way to fail.
*/
export function useAllIntegrationChoices(key: string, fields: readonly string[], isOpen: boolean) {
  return useQueries({
    queries: fields.map((field) => ({
      queryKey: qk.integrations.sub('choices', { key, field }),
      queryFn: () =>
        api('GET /integrations/{key}/fields/{field}/choices', { path: { key, field } }),
      enabled: isOpen,
      retry: false,
    })),
  });
}

/**
The albums of Immich a parent can pick from, asked of Immich itself while the
pick is open. The answer says how Immich answered.
*/
export function useImmichAlbums(isOpen: boolean) {
  return useQuery({
    queryKey: qk.integrations.sub('albums'),
    queryFn: () => api('GET /integrations/immich/albums'),
    enabled: isOpen,
    retry: false,
  });
}

/**
Up to six photos of one album, to see it before choosing it.
*/
export function useImmichPreview(id: string | undefined) {
  return useQuery({
    queryKey: qk.integrations.sub('album-preview', { id: id ?? '' }),
    queryFn: () => api('GET /integrations/immich/albums/{id}/preview', { path: { id: id ?? '' } }),
    enabled: id !== undefined && id !== '',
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
    // Never fresh: asked of the outside system, which tells nobody when it changes.
    staleTime: 0,
  });
}

/**
Sets one up: a value for each of its fields. The answer says which typed keys
the change forgot, when the address moved.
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
Tries one with its key, now, and says what came back: answering, not set up,
the key refused, a permission missing, or not reachable.
*/
export function useTestIntegration() {
  return useChange('POST /integrations/{key}/test', (key: string) => ({ path: { key } }));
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

/**
Types one key for a system. The server seals it and never sends it back. The
value rides in the request only: with a gcTime of 0 the finished write leaves
the mutation cache at once, so nothing keeps what was sent.
*/
export function useTypeSecret() {
  return useChange(
    'PUT /integrations/{key}/secrets/{name}',
    ({ key, name, value }: { key: string; name: string; value: string }) => ({
      path: { key, name },
      body: { value },
    }),
    { gcTime: 0 },
  );
}

/**
Forgets a key that was typed in Admin.
*/
export function useClearSecret() {
  return useChange(
    'DELETE /integrations/{key}/secrets/{name}',
    ({ key, name }: { key: string; name: string }) => ({ path: { key, name } }),
  );
}
