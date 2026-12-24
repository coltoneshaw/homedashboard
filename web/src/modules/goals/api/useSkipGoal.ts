import { useChange } from '@/lib/useChange';
import type { GoalSkipInput } from '@/lib/wire';

/**
Skips the window of a goal that holds a day. The server answers what it will not do: no such window, a window already over, a window already skipped.
*/
export function useSkipGoal() {
  return useChange('POST /goal-skips', (body: GoalSkipInput) => ({ body }));
}
