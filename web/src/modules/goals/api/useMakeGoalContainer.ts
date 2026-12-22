import type { GoalContainerInput } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Makes a goal container: the year at the top, or a pillar under it.
*/
export function useMakeGoalContainer() {
  return useChange('POST /goal-containers', (body: GoalContainerInput) => ({ body }));
}
