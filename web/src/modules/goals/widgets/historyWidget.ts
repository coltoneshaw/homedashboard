import { defineWidget } from '@/shared/board';
import { HistoryTile } from '../oneGoal/HistoryTile';
import { parseOneGoal, useOneGoalChoices } from '../oneGoal/oneGoalSettings';
import { HistoryPreview } from '../oneGoal/Previews';
import { noBudget } from './noBudget';

/**
history0
*/
export const historyWidget = defineWidget({
  id: 'goals.history',
  name: 'Over the year',
  sizes: ['2x1', '2x2'],
  parse: parseOneGoal,
  useChoices: () => useOneGoalChoices('goals.history', '2x1', (goal) => goal.shape === 'total'),
  emptyState: noBudget,
  Preview: HistoryPreview,
  Component: HistoryTile,
});
