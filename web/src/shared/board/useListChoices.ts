import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { ListSummary } from '@/lib/wire';

/**
The lists a reader may put on a tile, as the server sends them: only those
they may see. Nothing is asked while `isWanted` is false, and nothing is given
until the server has answered or when it fails.
*/
export function useListChoices(isWanted: boolean): readonly ListSummary[] {
  const query = useQuery({
    queryKey: qk.lists.list(),
    queryFn: () => api('GET /lists'),
    enabled: isWanted,
  });
  return query.data?.lists ?? [];
}
