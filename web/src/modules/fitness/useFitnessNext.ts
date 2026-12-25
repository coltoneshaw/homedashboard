import { queryOptions, useQueries, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Session } from './nextSessions';
import { fitnessKeys } from './useFitnessWeek';

/**
What a person's session on a day is filled from: the regular workout, each
lift's weight and the last time.
*/
function nextQuery(personId: number, session: Session) {
  return queryOptions({
    queryKey: fitnessKeys.sub('next', { personId, day: session.day, kind: session.kind }),
    queryFn: () =>
      api('GET /fitness/next', { query: { personId, day: session.day, kind: session.kind } }),
  });
}

/**
What a person's coming session is filled from.
*/
export function useFitnessNext(personId: number, session: Session) {
  return useQuery(nextQuery(personId, session));
}

/**
What each of a person's coming sessions is filled from, in order: the answer,
or undefined while it is coming or when it failed.
*/
export function useFitnessNexts(personId: number, sessions: readonly Session[]) {
  return useQueries({
    queries: sessions.map((session) => nextQuery(personId, session)),
    combine: (results) => results.map((result) => result.data),
  });
}
