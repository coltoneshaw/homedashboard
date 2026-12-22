import { defineWidget, noSettings } from '@/shared/board';
import { AllGoalsTile } from '../lists/AllGoalsTile';
import { AllGoalsPreview } from '../lists/listPreviews';
import { noGoals } from './emptyGoals';

export const allWidget = defineWidget({
  id: 'goals.all',
  name: 'Our goals',
  sizes: ['2x1', '2x2'],
  parse: noSettings,
  emptyState: noGoals,
  Preview: AllGoalsPreview,
  Component: AllGoalsTile,
});
