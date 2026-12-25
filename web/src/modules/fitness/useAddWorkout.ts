import type { FitnessWorkoutInput } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Logs a session for a parent.
*/
export function useAddWorkout() {
  return useChange('POST /fitness/workouts', (input: FitnessWorkoutInput) => ({ body: input }));
}
