import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { ModuleSettings } from '@/lib/wire';

/**
What a parent has set for one module, read through the module's own parser.
The parser never throws and gives its defaults for anything it does not
recognise, so a module always has settings: before the server answers, with
no server at all, and after the shape has changed under an old row.
*/
export function useModuleSettings<Settings>(
  moduleId: string,
  parse: (stored: unknown) => Settings,
): Settings {
  const query = useQuery({
    queryKey: qk.modules.sub('settings', { moduleId }),
    queryFn: () =>
      apiJson<ModuleSettings>('GET', `/modules/${encodeURIComponent(moduleId)}/settings`),
    retry: false,
    staleTime: 30_000,
  });
  return parse(query.data?.settings);
}

/**
Saves one module's settings, whole. A parent's session is needed; the
mutation's error says so when there is none.
*/
export function useSaveModuleSettings<Settings extends object>(moduleId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (settings: Settings) =>
      apiJson<ModuleSettings>('PUT', `/modules/${encodeURIComponent(moduleId)}/settings`, {
        settings,
      } satisfies ModuleSettings),
    onSuccess: (saved) => {
      client.setQueryData(qk.modules.sub('settings', { moduleId }), saved);
    },
  });
}
