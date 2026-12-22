import type { MoneyBudget, MoneyCategory } from '@/lib/wire';

/**
December 2026, day 20, as a parent is sent it: amounts included. Sample
amounts only; nothing here is a real household's.
*/
function limit(
  id: string,
  name: string,
  group: string,
  spent: number,
  of: number,
  last: number,
): MoneyCategory {
  const percent = Math.round((spent / of) * 100);
  return {
    id: `money.category.${id}`,
    name,
    group,
    kind: 'limit',
    percent,
    months: [
      { month: '2026-10-01', percent: Math.max(40, percent - 12) },
      { month: '2026-11-01', percent: last },
      { month: '2026-12-01', percent },
    ],
    amounts: { spentCents: spent * 100, limitCents: of * 100 },
  };
}

const categories: MoneyCategory[] = [
  limit('groceries', 'Groceries', 'Everyday', 520, 700, 81),
  limit('eating', 'Eating out', 'Everyday', 218, 180, 96),
  limit('fuel', 'Fuel', 'Transport', 96, 140, 72),
  limit('kids', 'Kids activities', 'Kids', 112, 160, 66),
  limit('home', 'Home', 'Everyday', 64, 120, 58),
  limit('fun', 'Fun', 'Everyday', 60, 100, 71),
  {
    id: 'money.category.camp',
    name: 'Summer camp',
    group: 'Saving',
    kind: 'pot',
    percent: 42,
    months: [{ month: '2026-12-01', percent: 42 }],
    amounts: { savedCents: 336_000, targetCents: 800_000 },
  },
];

// Spent on each of the first 20 days, in dollars. Day 1 is a Tuesday.
const DAYS = [
  62, 18, 0, 140, 36, 22, 210, 44, 0, 25, 98, 31, 0, 175, 52, 28, 64, 0, 120, 40,
];
const busiest = Math.max(...DAYS);

const saved = [
  ['2026-07-01', 28],
  ['2026-08-01', 31],
  ['2026-09-01', 33],
  ['2026-10-01', 35],
  ['2026-11-01', 38],
  ['2026-12-01', 42],
] as const;

/**
The sample month every mockup draws.
*/
export const budget: MoneyBudget = {
  month: '2026-12-01',
  day: 20,
  days: 31,
  gone: 65,
  categories,
  groups: [],
  total: {
    id: 'money.budget',
    name: 'The whole budget',
    percent: 76,
    months: [],
    amounts: { spentCents: 107_000, limitCents: 140_000 },
  },
  spending: DAYS.map((spent, index) => {
    const percent = Math.round((spent / busiest) * 100);
    return {
      day: index + 1,
      percent,
      level: percent === 0 ? 0 : Math.min(4, Math.ceil(percent / 25)),
      spentCents: spent * 100,
    };
  }),
  savings: saved.map(([month, share]) => ({
    month,
    ofHighest: Math.min(100, share + 55),
    ofTarget: share,
    savedCents: Math.round((share / 100) * 800_000),
    targetCents: 800_000,
  })),
  went: [
    { id: 'money.category.groceries', name: 'Groceries', percent: 49, lastMonthPercent: 44 },
    { id: 'money.category.eating', name: 'Eating out', percent: 20, lastMonthPercent: 26 },
    { id: 'money.category.kids', name: 'Kids activities', percent: 10, lastMonthPercent: 9 },
    { id: 'money.category.fuel', name: 'Fuel', percent: 9, lastMonthPercent: 10 },
    { id: 'money.category.home', name: 'Home', percent: 6, lastMonthPercent: 5 },
    { id: 'money.category.fun', name: 'Fun', percent: 6, lastMonthPercent: 6 },
  ],
  goals: [],
  biggestDays: [],
};
