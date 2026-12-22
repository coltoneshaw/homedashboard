import type { GoalContainerPatch } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Changes a goal container's name, note, question, dates or place.
*/
export function useChangeGoalContainer() {
  return useChange(
    'PATCH /goal-containers/{id}',
    (given: { id: number; change: GoalContainerPatch }) => ({
      path: { id: given.id },
      body: given.change,
    }),
  );
}
