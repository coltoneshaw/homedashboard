import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { fitnessKeys } from './useFitnessWeek';

/**
One session with its splits and sets, read while its sheet is open. The
server answers only a reader allowed to see that person's training.
*/
export function useWorkout(id: number | undefined) {
  return useQuery({
    queryKey: fitnessKeys.sub('workout', { id: id ?? 0 }),
    queryFn: () => api('GET /fitness/workouts/{id}', { path: { id: id ?? 0 } }),
    enabled: id !== undefined,
  });
}
