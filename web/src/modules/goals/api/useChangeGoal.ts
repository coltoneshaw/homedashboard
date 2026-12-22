import type { GoalChange } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Changes a goal, or closes it (state closed with how it ended) and opens it again.
*/
export function useChangeGoal() {
  return useChange('PATCH /goals/{id}', (given: { id: number; change: GoalChange }) => ({
    path: { id: given.id },
    body: given.change,
  }));
}
