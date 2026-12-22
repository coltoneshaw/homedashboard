import { defineWidget } from '@/shared/board';
import { StepsTile } from '../oneGoal/StepsTile';
import { parseOneGoal, useOneGoalChoices } from '../oneGoal/oneGoalSettings';
import { StepsPreview } from '../oneGoal/Previews';
import { noBudget } from './noBudget';

/**
steps0
*/
export const stepsWidget = defineWidget({
  id: 'goals.steps',
  name: 'Steps',
  sizes: ['1x1', '2x1', '2x2'],
  parse: parseOneGoal,
  useChoices: () => useOneGoalChoices('goals.steps', '2x1', (goal) => goal.shape === 'steps'),
  emptyState: noBudget,
  Preview: StepsPreview,
  Component: StepsTile,
});
