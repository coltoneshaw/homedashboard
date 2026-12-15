import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useChange } from '@/lib/useChange';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

/**
Every module as the server knows it, and whether this family has it on.
*/
export function useModuleSwitches() {
  return useQuery({
    queryKey: qk.modules.all(),
    queryFn: () => api('GET /modules'),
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
  return useChange(
    'PUT /modules/{id}',
    ({ id, isEnabled }: { id: string; isEnabled: boolean }) => ({
      path: { id },
      body: { isEnabled },
    }),
    {
      after: (list) => {
        client.setQueryData(qk.modules.all(), list);
      },
    },
  );
}
