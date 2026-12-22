import { defineWidget } from '@/shared/board';
import { PaceTile } from '../oneGoal/PaceTile';
import { parseOneGoal, useOneGoalChoices } from '../oneGoal/oneGoalSettings';
import { PacePreview } from '../oneGoal/Previews';
import { noBudget } from './noBudget';

/**
pace0
*/
export const paceWidget = defineWidget({
  id: 'goals.pace',
  name: 'Pace',
  sizes: ['1x1', '2x1'],
  parse: parseOneGoal,
  useChoices: () =>
    useOneGoalChoices('goals.pace', '1x1', (goal) =>
      goal.tracks.some((track) => track.running !== undefined || track.ask !== undefined),
    ),
  emptyState: noBudget,
  Preview: PacePreview,
  Component: PaceTile,
});
