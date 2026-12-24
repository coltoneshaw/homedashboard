import { useChange } from '@/lib/useChange';

/**
Removes a session.
*/
export function useRemoveWorkout() {
  return useChange('DELETE /fitness/workouts/{id}', (id: number) => ({ path: { id } }));
}
