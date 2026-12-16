import type { Metric } from '@/shared/board';
import type { GoalStatusName, TrendPoint } from '@/shared/ds';
import { sampleCategories, sampleFunds, sampleMonth } from './moneyFixtures';

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/**
Names the months for a run of month-by-month values that ends in December.
*/
function monthly(values: readonly number[]): TrendPoint[] {
  const start = MONTHS.length - values.length;
  return values.map((value, index) => ({ label: MONTHS[start + index] ?? '', value }));
}

/**
How far behind its pace a pot can be and still only need a push.
*/
const PUSH = 5;

function fundStatus(saved: number, pace: number): GoalStatusName {
  if (saved >= 100) return 'done';
  if (saved >= pace) return 'on-track';
  return saved >= pace - PUSH ? 'push' : 'behind';
}

function limitStatus(used: number): GoalStatusName {
  if (used >= 100) return 'behind';
  return used > sampleMonth.gone ? 'push' : 'on-track';
}

/**
What Money lets a goal follow instead of being kept up by hand: a savings
pot for a money goal, a budget category for a limit. Each is read as a
share, never an amount, and each is for the parents alone: a tile is linked
to one only on a board behind the parent PIN.
*/
export const moneyMetrics: readonly Metric[] = [
  ...sampleFunds.map((fund): Metric => ({
    id: fund.id,
    name: fund.name,
    place: 'Money',
    isParentsOnly: true,
    type: 'money',
    read: () => ({
      progress: {
        kind: 'number',
        value: fund.saved,
        target: 100,
        unit: 'percent',
        isPercentOnly: true,
        pace: fund.pace,
      },
      status: fundStatus(fund.saved, fund.pace),
      history: monthly(fund.byMonth),
    }),
  })),
  ...sampleCategories.map((category): Metric => ({
    id: category.id,
    name: `${category.name} budget`,
    place: 'Money',
    isParentsOnly: true,
    type: 'limit',
    read: () => ({
      progress: { kind: 'limit', used: category.used, pace: sampleMonth.gone },
      status: limitStatus(category.used),
    }),
  })),
];
