import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Session, StartPinSession } from '@/lib/wire';

/**
Who this screen is, as the server sees it: an enrolled wall, a parent who
has tapped their PIN, or nobody.
*/
export function useSession() {
  return useQuery({
    queryKey: qk.session.all(),
    queryFn: () => apiJson<Session>('GET', '/session'),
    // A screen with no server behind it is nobody, at once.
    retry: false,
    staleTime: 30_000,
  });
}

/**
Signs in whoever the PIN belongs to on this screen. Everything this screen
holds was fetched as someone else, so all of it is fetched again.
*/
export function useStartPin() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: StartPinSession) => apiJson<Session>('POST', '/session/pin', input),
    onSuccess: (session) => {
      client.setQueryData(qk.session.all(), session);
      void client.invalidateQueries();
    },
  });
}
