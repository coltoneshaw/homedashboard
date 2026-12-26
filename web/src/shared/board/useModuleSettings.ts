import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { readerTurn } from '@/lib/readerTurn';

/**
What a parent has set for one module, read through the module's own parser.
The parser never throws and gives its defaults for anything it does not
recognize, so a module always has settings: before the server answers, with
no server at all, and after the shape has changed under an old row.
*/
export function useModuleSettings<Settings>(
  moduleId: string,
  parse: (stored: unknown) => Settings,
): Settings {
  const query = useQuery({ ...moduleSettingsQuery(moduleId), retry: false });
  return parse(query.data?.settings);
}

/**
The read of one module's settings: what `useModuleSettings` runs and what a
board fetches before it is opened, for a tile drawn by them.
*/
export function moduleSettingsQuery(moduleId: string) {
  return queryOptions({
    queryKey: qk.modules.sub('settings', { moduleId }),
    queryFn: () => api('GET /modules/{id}/settings', { path: { id: moduleId } }),
  });
}

/**
Saves one module's settings. The server merges at the top level: a key sent
replaces the stored one, a key left out is kept, and null removes it. A
parent's session is needed; the mutation's error says so when there is none.
*/
export function useSaveModuleSettings<Settings extends object>(moduleId: string) {
  const client = useQueryClient();
  return useMutation({
    onMutate: () => ({ turn: readerTurn(client) }),
    mutationFn: (settings: Settings) =>
      api('PUT /modules/{id}/settings', { path: { id: moduleId }, body: { settings } }),
    onSuccess: (saved, _settings, kept) => {
      // Saved as whoever was here: someone else is here now, and is not shown it.
      if (kept.turn !== readerTurn(client)) return;
      client.setQueryData(qk.modules.sub('settings', { moduleId }), saved);
    },
  });
}
