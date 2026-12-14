import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson, apiVoid } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { ApiTokenCreated, ApiTokenInput, ApiTokenList } from '@/lib/wire';

/**
The service tokens other systems call the API with. Parents only.
*/
export function useTokens() {
  return useQuery({
    queryKey: qk.tokens.list(),
    queryFn: () => apiJson<ApiTokenList>('GET', '/tokens'),
    select: (list) => list.tokens,
  });
}

/**
Makes a service token. The answer carries its secret, which is shown once.
*/
export function useCreateToken() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: ApiTokenInput) => apiJson<ApiTokenCreated>('POST', '/tokens', input),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.tokens.all() }),
  });
}

/**
Revokes a service token: whatever uses it is refused from then on.
*/
export function useRevokeToken() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiVoid('DELETE', `/tokens/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.tokens.all() }),
  });
}
