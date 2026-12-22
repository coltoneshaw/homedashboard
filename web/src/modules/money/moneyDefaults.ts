import type { Placement } from '@/shared/board';

/**
How the Money screen starts: the budget used and the days left, where the money went, the budget by category, all savings and
spending day by day.
*/
export const moneyDefaults: readonly Placement[] = [
  { id: 'money.used', widget: 'money.used', size: '1x1' },
  { id: 'money.days', widget: 'money.days', size: '1x1' },
  { id: 'money.went', widget: 'money.went', size: '2x1' },
  { id: 'money.budget', widget: 'money.budget', size: '2x2' },
  { id: 'money.savings', widget: 'money.savings', size: '2x1' },
  { id: 'money.spending', widget: 'money.spending', size: '2x2' },
];
