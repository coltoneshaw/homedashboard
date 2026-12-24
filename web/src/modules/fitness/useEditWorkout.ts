import type { FitnessWorkoutEdit } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Changes a session whole: what the body leaves out is taken away, so the
caller sends everything the sheet showed.
*/
export function useEditWorkout() {
  return useChange(
    'PUT /fitness/workouts/{id}',
    (given: { id: number; edit: FitnessWorkoutEdit }) => ({
      path: { id: given.id },
      body: given.edit,
    }),
  );
}
