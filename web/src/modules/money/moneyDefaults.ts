import type { Placement } from '@/shared/board';

/**
How the Money screen starts: the budget used and the days left, where the money went, then
the budget by category beside spending day by day, so the two tall tiles share their rows
and a board that scrolls a row at a time never rests with one cut, then all savings beside
money in and out, and last what is coming up with what waits for a parent.
*/
export const moneyDefaults: readonly Placement[] = [
  { id: 'money.used', widget: 'money.used', size: '1x1' },
  { id: 'money.days', widget: 'money.days', size: '1x1' },
  { id: 'money.went', widget: 'money.went', size: '2x1' },
  { id: 'money.budget', widget: 'money.budget', size: '2x2' },
  { id: 'money.spending', widget: 'money.spending', size: '2x1' },
  { id: 'money.savings', widget: 'money.savings', size: '2x1' },
  { id: 'money.flow', widget: 'money.flow', size: '2x1' },
  { id: 'money.coming', widget: 'money.coming', size: '2x1' },
  { id: 'money.waiting', widget: 'money.waiting', size: '2x1' },
  { id: 'money.accounts', widget: 'money.accounts', size: '2x1' },
];
