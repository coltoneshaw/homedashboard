import type { GoalNew } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Makes a goal. What the server refuses, it says in words: a goal with no target, a person who is not in the household.
*/
export function useMakeGoal() {
  return useChange('POST /goals', (body: GoalNew) => ({ body }));
}
