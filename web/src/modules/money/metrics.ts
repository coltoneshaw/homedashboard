import { clampPercent } from '@/lib/math';
import { api } from '@/lib/api';
import type { MoneyBudget, MoneyCategory } from '@/lib/wire';
import type { Metric, MetricReading, MetricSource } from '@/shared/board';
import type { TrendPoint } from '@/shared/ds';
import { monthShort } from './budgetWords';
import { moneyKeys } from './useBudget';

function history(category: MoneyCategory): TrendPoint[] {
  return category.months.map((each) => ({ label: monthShort(each.month), value: each.percent }));
}

/**
How a limit is going: fine while the month has gone faster than the money,
a push once the money has gone faster, and behind once it is all used.
*/
function limitStatus(used: number, gone: number): NonNullable<MetricReading['status']> {
  if (used >= 100) return { tone: 'urgent', label: 'Behind' };
  return used > gone
    ? { tone: 'attention', label: 'Needs a push' }
    : { tone: 'plain', label: 'On track' };
}

/**
One category as a number to follow: a pot as how far along it is, a limit
as how much of it is used against how much of the month has gone. Always a
share, never an amount. Its id is the one it has under Admin, Visibility.
*/
function metricOf(category: MoneyCategory, gone: number): Metric {
  const percent = clampPercent(category.percent);
  if (category.kind === 'pot') {
    return {
      id: category.id,
      name: category.name,
      group: 'Money',
      kind: 'pot',
      reading: {
        percent,
        value: category.percent,
        unit: { kind: 'percent' },
        words: 'of the way',
        status:
          category.percent >= 100
            ? { tone: 'good', label: 'Done' }
            : { tone: 'plain', label: 'On track' },
        history: history(category),
      },
    };
  }
  return {
    id: category.id,
    name: `${category.name} budget`,
    group: 'Money',
    kind: 'limit',
    reading: {
      percent,
      // A limit's figure stops at 100 and says so; a pot's goes past it.
      value: percent,
      unit: { kind: 'percent' },
      words: category.percent >= 100 ? 'Limit reached' : 'of the limit used',
      status: limitStatus(category.percent, gone),
      history: history(category),
    },
  };
}

/**
Money out as a share of money in this month, for a reader the server sent
a flow. Never worked out here: the share is the server's.
*/
function flowMetric(budget: MoneyBudget): Metric | undefined {
  const percent = budget.flow?.inOutPercent;
  if (percent === undefined) return undefined;
  return {
    id: 'money.flow',
    name: 'Money out against money in',
    group: 'Money',
    kind: 'limit',
    reading: {
      percent: Math.max(0, Math.min(percent, 100)),
      value: percent,
      unit: { kind: 'percent' },
      words: 'of what came in went out',
      status:
        percent > 100
          ? { tone: 'urgent', label: 'More out than in' }
          : { tone: 'plain', label: 'On track' },
      history: (budget.flow?.months ?? []).map((each) => ({
        label: monthShort(each.month),
        value: each.inOutPercent,
      })),
    },
  };
}

/**
The budget as numbers to follow, for a goal or a tile.
*/
function metricsOf(budget: MoneyBudget): readonly Metric[] {
  const categories = budget.categories.map((category) => metricOf(category, budget.gone));
  const flow = flowMetric(budget);
  return flow ? [...categories, flow] : categories;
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
