import { api } from '@/lib/api';
import type { MoneyBudget, MoneyCategory } from '@/lib/wire';
import type { Metric, MetricSource } from '@/shared/board';
import type { GoalStatusName, TrendPoint } from '@/shared/ds';
import { monthShort } from './budgetWords';
import { moneyKeys } from './useBudget';

function history(category: MoneyCategory): TrendPoint[] {
  return category.months.map((each) => ({ label: monthShort(each.month), value: each.percent }));
}

function limitStatus(used: number, gone: number): GoalStatusName {
  if (used >= 100) return 'behind';
  return used > gone ? 'push' : 'on-track';
}

/**
One category as a number to follow: a pot as how far along it is, a limit
as how much of it is used against how much of the month has gone. Its id is
the one it has under Admin, Visibility.
*/
function metricOf(category: MoneyCategory, gone: number): Metric {
  if (category.kind === 'pot') {
    return {
      id: category.id,
      name: category.name,
      place: 'Money',
      type: 'money',
      progress: {
        kind: 'number',
        value: category.percent,
        target: 100,
        unit: 'percent',
        isPercentOnly: true,
      },
      status: category.percent >= 100 ? 'done' : 'on-track',
      history: history(category),
    };
  }
  return {
    id: category.id,
    name: `${category.name} budget`,
    place: 'Money',
    type: 'limit',
    progress: { kind: 'limit', used: category.percent, pace: gone },
    status: limitStatus(category.percent, gone),
    history: history(category),
  };
}

/**
The budget as numbers to follow, for a goal or a tile.
*/
function metricsOf(budget: MoneyBudget): readonly Metric[] {
  return budget.categories.map((category) => metricOf(category, budget.gone));
}

/**
What Money lets a tile or a goal follow instead of being kept up by hand:
each budget category the server sends whoever is at the screen. Each is read
as a share, never an amount. Who is sent which is a parent's to say in
Admin, Visibility; nothing here decides it.
*/
export const moneyMetrics: MetricSource = {
  queryKey: moneyKeys.sub('metrics'),
  read: async () => metricsOf(await api('GET /money/budget')),
};
