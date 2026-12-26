import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { useChange } from '@/lib/useChange';
import type {
  FitnessSessionInput,
  FitnessSessionLiftInput,
  FitnessSessionSetInput,
} from '@/lib/wire';
import { fitnessKeys } from './useFitnessWeek';

/**
The lifts in progress the reader may see, one for each parent at most.
*/
export function useFitnessSessions() {
  return useQuery({
    queryKey: fitnessKeys.sub('sessions'),
    queryFn: () => api('GET /fitness/sessions'),
  });
}

/**
One set of a lift in progress, replaced whole.
*/
export function useChangeSessionSet() {
  return useChange(
    'PATCH /fitness/sessions/{id}/sets/{n}',
    ({ id, n, set }: { id: number; n: number; set: FitnessSessionSetInput }) => ({
      path: { id, n },
      body: set,
    }),
  );
}

/**
Adds a set to the end of one lift in progress, a copy of its last.
*/
export function useAddSessionSet() {
  return useChange(
    'POST /fitness/sessions/{id}/lifts/{name}/sets',
    ({ id, name }: { id: number; name: string }) => ({ path: { id, name } }),
  );
}

/**
Removes one set of a lift in progress; the sets after it move up one.
*/
export function useRemoveSessionSet() {
  return useChange(
    'DELETE /fitness/sessions/{id}/sets/{n}',
    ({ id, n }: { id: number; n: number }) => ({
      path: { id, n },
    }),
  );
}

/**
Saves a lift in progress as a workout.
*/
export function useFinishSession() {
  return useChange('POST /fitness/sessions/{id}/finish', (id: number) => ({ path: { id } }));
}

/**
Throws a lift in progress away.
*/
export function useDropSession() {
  return useChange('DELETE /fitness/sessions/{id}', (id: number) => ({ path: { id } }));
}

/**
The plates on each side of the bar for a weight, heaviest first.
*/
export function useFitnessPlates(tenths: number) {
  return useQuery({
    queryKey: fitnessKeys.sub('plates', { tenths }),
    queryFn: () => api('GET /fitness/plates', { query: { tenths } }),
    placeholderData: keepPreviousData,
  });
}

/**
Every person's regular workouts, the ones a lift starts from.
*/
export function useFitnessRegulars() {
  return useQuery({
    queryKey: fitnessKeys.sub('regulars'),
    queryFn: () => api('GET /fitness/regulars'),
  });
}

/**
Starts a lift: from a regular workout, filled with each next weight, or blank.
*/
export function useStartSession() {
  return useChange('POST /fitness/sessions', (body: FitnessSessionInput) => ({ body }));
}

/**
The exercises a person knows, each with its next sets and weight: planned ones first.
*/
export function useFitnessExercises(personId: number) {
  return useQuery({
    queryKey: fitnessKeys.sub('exercises', { personId }),
    queryFn: () => api('GET /fitness/exercises', { query: { personId } }),
  });
}

/**
Adds an exercise to the end of a lift in progress.
*/
export function useAddSessionLift() {
  return useChange(
    'POST /fitness/sessions/{id}/lifts',
    ({ id, lift }: { id: number; lift: FitnessSessionLiftInput }) => ({
      path: { id },
      body: lift,
    }),
  );
}

export function useRemoveSessionLift() {
  return useChange(
    'DELETE /fitness/sessions/{id}/lifts/{order}',
    ({ id, order }: { id: number; order: number }) => ({ path: { id, order } }),
  );
}

export function useMoveSessionLift() {
  return useChange(
    'POST /fitness/sessions/{id}/lifts/{order}/move',
    ({ id, order, to }: { id: number; order: number; to: number }) => ({
      path: { id, order },
      body: { to },
    }),
  );
}
