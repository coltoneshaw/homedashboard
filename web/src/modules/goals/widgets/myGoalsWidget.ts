import { defineWidget, noSettings } from '@/shared/board';
import { MyGoalsPreview, MyGoalsTile } from '../MyGoalsTile';
import { noGoals } from './emptyGoals';

export const myGoalsWidget = defineWidget({
  id: 'goals.mine',
  name: 'My goals',
  sizes: ['2x1', '1x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: noGoals,
  Preview: MyGoalsPreview,
  Component: MyGoalsTile,
});
