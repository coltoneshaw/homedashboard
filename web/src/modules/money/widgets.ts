import { defineWidget, fieldSettings, noSettings } from '@/shared/board';
import {
  BudgetTile,
  BudgetUsedTile,
  DaysLeftTile,
  SavingsTile,
  SpendCalendarTile,
  WentTile,
  YearSoFarTile,
} from './MoneyTiles';
import type { YearSettings } from './MoneyTiles';

// The budget's own tiles show what the server sends whoever is at the
// screen, so they go on any board. The goals on the Money board are the
// goals module's own `goals.goal` tile, placed there by id: Money declares
// none of them.

const nothingSpent = {
  'GET /money/budget': () => ({
    month: '2026-12-01',
    day: 1,
    days: 31,
    gone: 3,
    categories: [],
    groups: [],
    spending: [],
    savings: [],
    went: [],
  }),
};

export const budgetUsedWidget = defineWidget({
  id: 'money.used',
  name: 'Budget used',
  sizes: ['1x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Component: BudgetUsedTile,
});

export const daysLeftWidget = defineWidget({
  id: 'money.days',
  name: 'Days left',
  sizes: ['1x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Component: DaysLeftTile,
});

export const budgetWidget = defineWidget({
  id: 'money.budget',
  name: "This month's budget",
  sizes: ['2x2', '2x3', '3x2', '1x3'],
  parse: noSettings,
  emptyState: nothingSpent,
  Component: BudgetTile,
});

export const yearSoFarWidget = defineWidget({
  id: 'money.year',
  name: 'How the year is going',
  sizes: ['2x1', '3x1', '1x1'],
  ...fieldSettings<YearSettings>({
    defaults: { follow: '' },
    fields: [{ kind: 'follow', key: 'follow', label: 'Which limit', types: ['limit'] }],
  }),
  Component: YearSoFarTile,
});

export const spendCalendarWidget = defineWidget({
  id: 'money.spending',
  name: 'Spending day by day',
  sizes: ['2x2'],
  parse: noSettings,
  emptyState: nothingSpent,
  Component: SpendCalendarTile,
});

export const wentWidget = defineWidget({
  id: 'money.went',
  name: 'Where the money went',
  sizes: ['2x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Component: WentTile,
});

export const savingsWidget = defineWidget({
  id: 'money.savings',
  name: 'All savings',
  sizes: ['2x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Component: SavingsTile,
});
