import { defineWidget, noSettings } from '@/shared/board';
import { MyGoalsTile } from '../MyGoalsTile';
import { noBudget } from './noBudget';

export const myGoalsWidget = defineWidget({
  id: 'goals.mine',
  name: 'My goals',
  sizes: ['2x3', '3x3', '2x2', '1x3'],
  isPersonal: true,
  parse: noSettings,
  emptyState: noBudget,
  Component: MyGoalsTile,
});
