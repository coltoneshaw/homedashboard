import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PersonList, Session, StartPinSession } from '@/lib/wire';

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
The grown-ups who can unlock this screen: parents with a PIN. Asked for only
while someone is being asked who they are.
*/
export function useParentsWithPin(isAsked: boolean) {
  return useQuery({
    queryKey: qk.people.list(),
    queryFn: () => apiJson<PersonList>('GET', '/people'),
    enabled: isAsked,
    select: (list) => list.people.filter((person) => person.role === 'parent' && person.hasPin),
  });
}

/**
Signs a person in on this screen with their PIN. Everything this screen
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
