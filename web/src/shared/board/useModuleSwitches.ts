import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { ModuleInput, ModuleList } from '@/lib/wire';

/**
Every module as the server knows it, and whether this family has it on.
*/
export function useModuleSwitches() {
  return useQuery({
    queryKey: qk.modules.all(),
    queryFn: () => apiJson<ModuleList>('GET', '/modules'),
    // A screen with no server behind it has everything on, at once.
    retry: false,
    staleTime: 30_000,
  });
}

/**
Switches one module on or off. The list the server answers with is what
every reader sees next, so the dock and the boards follow at once.
*/
export function useSwitchModule() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, isEnabled }: { id: string; isEnabled: boolean }) =>
      apiJson<ModuleList>('PUT', `/modules/${encodeURIComponent(id)}`, {
        isEnabled,
      } satisfies ModuleInput),
    onSuccess: (list) => {
      client.setQueryData(qk.modules.all(), list);
    },
  });
}
