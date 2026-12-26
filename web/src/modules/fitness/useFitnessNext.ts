import { queryOptions, useQuery } from '@tanstack/react-query';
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
A person's coming sessions, from today through 13 days on, each filled from
the plan and the last time: one call for the tall Next tile.
*/
export function useFitnessComing(personId: number) {
  return useQuery({
    queryKey: fitnessKeys.sub('coming', { personId }),
    queryFn: () => api('GET /fitness/coming', { query: { personId } }),
  });
}

/**
What one of a person's lift regulars would be filled with if started today.
*/
export function useFitnessNextRegular(personId: number, regularId: number) {
  return useQuery({
    queryKey: fitnessKeys.sub('next', { personId, kind: 'lift', regularId }),
    queryFn: () => api('GET /fitness/next', { query: { personId, kind: 'lift', regularId } }),
  });
}
