import { useChange } from '@/lib/useChange';

/**
Ticks a step of a list, or takes the tick back.
*/
export function useTickGoalStep() {
  return useChange(
    'PUT /goals/{id}/steps/{stepId}',
    (given: { id: number; stepId: number; isDone: boolean }) => ({
      path: { id: given.id, stepId: given.stepId },
      body: { isDone: given.isDone },
    }),
  );
}
