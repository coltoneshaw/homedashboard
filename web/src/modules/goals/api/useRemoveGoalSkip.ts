import { useChange } from '@/lib/useChange';

/**
Takes a parent's skip off, so its window counts again.
*/
export function useRemoveGoalSkip() {
  return useChange('DELETE /goal-skips/{id}', (id: number) => ({ path: { id } }));
}
