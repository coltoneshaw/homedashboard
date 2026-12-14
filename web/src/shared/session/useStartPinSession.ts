import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Session, StartPinSession } from '@/lib/wire';

/**
Unlocks this device as a person. The answer is the new session, so it goes
straight into the cache; everything else is asked for again, because what a
parent may see is more than what the wall may.
*/
export function useStartPinSession() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: StartPinSession) => apiJson<Session>('POST', '/session/pin', input),
    onSuccess: (session) => {
      client.setQueryData(qk.session.all(), session);
      void client.invalidateQueries({ predicate: (query) => query.queryKey[0] !== 'session' });
    },
  });
}
