import { useQueryClient } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { mergeUses } from './uses';

/**
Asks the server what uses a module or some things, at the moment a parent is
about to switch it off or hide them. It is asked fresh each time: the answer
is the warning, so it is never an old one.
*/
export function useAskUses() {
  const client = useQueryClient();
  const ofModule = (id: string) =>
    client.query({
      queryKey: qk.modules.sub('uses', { id }),
      queryFn: () => api('GET /modules/{id}/uses', { path: { id } }),
      staleTime: 0,
    });
  const ofThings = async (ids: readonly string[]) =>
    mergeUses(
      await Promise.all(
        ids.map((thing) =>
          client.query({
            queryKey: qk.visibility.sub('uses', { thing }),
            queryFn: () => api('GET /visibility/{thing}/uses', { path: { thing } }),
            staleTime: 0,
          }),
        ),
      ),
    );
  return { ofModule, ofThings };
}
