import type { GoalContainer, GoalContainerChange } from '@/lib/wire';
import { useChange } from '@/lib/useChange';

/**
Replaces a goal container whole: name, note, question, dates and place. A date left out is cleared.
*/
export function useChangeGoalContainer() {
  return useChange(
    'PUT /goal-containers/{id}',
    (given: { id: number; change: GoalContainerChange }) => ({
      path: { id: given.id },
      body: given.change,
    }),
  );
}

/**
A container as it stands, as the whole input of a change, with some of it replaced.
*/
export function wholeContainer(
  container: GoalContainer,
  replaced: Partial<GoalContainerChange> = {},
): GoalContainerChange {
  return {
    name: container.name,
    note: container.note,
    question: container.question,
    ...(container.startOn !== undefined && { startOn: container.startOn }),
    ...(container.endOn !== undefined && { endOn: container.endOn }),
    sortOrder: container.sortOrder,
    ...replaced,
  };
}
