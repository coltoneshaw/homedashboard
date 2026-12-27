import { defineWidget } from '@/shared/board';
import { useGoalList } from '../api/useGoalList';
import { GOAL_TILE, goalSizes, sizeOfGoal } from '../goalsBoard';
import { GoalTile } from '../GoalTile';
import { parseOneGoal } from '../oneGoal/oneGoalSettings';
import { GoalPreview } from '../parts/GoalPreview';
import { GoalMakeForm } from './GoalMakeForm';
import { noBudget } from './noBudget';

/**
Every goal the reader may see that is still going, as something a parent can put on a board. A tile follows the series, so it carries on when a goal repeats.
*/
function useGoalChoices() {
  const { data } = useGoalList({ state: 'active' });
  return (data?.goals ?? []).map((goal) => ({
    id: `${GOAL_TILE}:${String(goal.seriesId)}`,
    label: goal.title,
    size: sizeOfGoal(goal),
    settings: { seriesId: goal.seriesId },
  }));
}

export const goalWidget = defineWidget({
  id: GOAL_TILE,
  name: 'A goal',
  sizes: goalSizes,
  parse: parseOneGoal,
  useChoices: useGoalChoices,
  make: { label: 'New goal', Form: GoalMakeForm },
  emptyState: noBudget,
  Preview: GoalPreview,
  Component: GoalTile,
});
