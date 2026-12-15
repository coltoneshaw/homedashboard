import { sampleCategories, sampleFunds, sampleMonth } from '@/features/money/moneyFixtures';
import type { GoalLinkOption, GoalProgress, GoalStatusName, TrendPoint } from '@/shared/ds';

/**
What a goal reads from the thing it follows.
*/
interface Reading {
  progress: GoalProgress;
  status: GoalStatusName;
  history?: readonly TrendPoint[];
}

interface GoalLink extends GoalLinkOption {
  read: () => Reading;
}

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
Everything on the dashboard a goal can follow instead of being kept up by
hand. Today that is Money: a savings pot for a money goal, a budget
category for a limit. Each is read as a share, never an amount. The
calendar and the chores can join this list the same way.
*/
export const goalLinks: readonly GoalLink[] = [
  ...sampleFunds.map((fund): GoalLink => ({
    id: fund.id,
    name: fund.name,
    place: 'Money',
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
  ...sampleCategories.map((category): GoalLink => ({
    id: category.id,
    name: `${category.name} budget`,
    place: 'Money',
    type: 'limit',
    read: () => ({
      progress: { kind: 'limit', used: category.used, pace: sampleMonth.gone },
      status: limitStatus(category.used),
    }),
  })),
];

/**
The link a goal follows, when it follows one that still exists.
*/
export function linkOf(linkId: string | undefined): GoalLink | undefined {
  return linkId === undefined ? undefined : goalLinks.find((link) => link.id === linkId);
}
