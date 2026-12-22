import { defineWidget } from '@/shared/board';
import { GOAL_TILE, goalPlacement, goalSizes } from '../goalsBoard';
import { useGoals } from '../goalsStore';
import { GoalTile } from '../GoalTile';
import { GoalPreview } from '../parts/GoalPreview';
import { noBudget } from './noBudget';

function parseGoal(raw: unknown): { goalId: string } {
  return {
    goalId:
      typeof raw === 'object' && raw !== null && 'goalId' in raw && typeof raw.goalId === 'string'
        ? raw.goalId
        : '',
  };
}

/**
Every goal the wall may show, as something a parent can put on a board.
*/
function useGoalChoices() {
  return useGoals()
    .goals.filter((goal) => goal.isParentsOnly !== true)
    .map((goal) => {
      const { id, size, settings } = goalPlacement(goal);
      return { id, label: goal.title, size, settings };
    });
}

export const goalWidget = defineWidget({
  id: GOAL_TILE,
  name: 'A goal',
  sizes: goalSizes,
  parse: parseGoal,
  useChoices: useGoalChoices,
  emptyState: noBudget,
  Preview: GoalPreview,
  Component: GoalTile,
});
