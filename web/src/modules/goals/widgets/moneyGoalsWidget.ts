import { defineWidget, noSettings } from '@/shared/board';
import { MoneyGoalsTile } from '../MoneyGoalsTile';
import { noBudget } from './noBudget';

export const moneyGoalsWidget = defineWidget({
  id: 'goals.money',
  isSample: true,
  name: 'Money goals',
  sizes: ['2x2', '2x1', '1x2', '2x3'],
  // The money goals are the parents': offered only on a board behind the PIN.
  isParentsOnly: true,
  parse: noSettings,
  emptyState: noBudget,
  Component: MoneyGoalsTile,
});
