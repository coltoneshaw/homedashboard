import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Session } from '@/lib/wire';

/**
`GET /session`. Given a session to start from (tests do this), it is used as
it is and only asked for again when something invalidates it.
*/
export function useSessionQuery(initial?: Session) {
  return useQuery({
    queryKey: qk.session.all(),
    queryFn: () => apiJson<Session>('GET', '/session'),
    ...(initial !== undefined && { initialData: initial, staleTime: Infinity }),
  });
}
