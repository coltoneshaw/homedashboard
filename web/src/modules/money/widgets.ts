import { defineWidget, fieldSettings, noSettings } from '@/shared/board';
import { ApprovalsTile, BudgetTile, CheckInTile, DecidedTile, YearSoFarTile } from './MoneyTiles';
import type { YearSettings } from './MoneyTiles';

// Every tile here reads the budget, from YNAB or, once it has moved, Actual
// Budget: it shows when either is on.
const BUDGET = ['ynab', 'actual'] as const;

// The budget's own tiles show what the server sends whoever is at the
// screen, so they go on any board. What the family asked to buy and the
// monthly sit-down are the parents' own.

export const budgetWidget = defineWidget({
  id: 'money.budget',
  needs: BUDGET,
  name: "This month's budget",
  sizes: ['2x2', '2x3', '3x2', '1x3'],
  parse: noSettings,
  emptyState: {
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
  },
  Component: BudgetTile,
});

export const yearSoFarWidget = defineWidget({
  id: 'money.year',
  needs: BUDGET,
  name: 'How the year is going',
  sizes: ['2x1', '3x1', '1x1'],
  ...fieldSettings<YearSettings>({
    defaults: { follow: '' },
    fields: [{ kind: 'follow', key: 'follow', label: 'Which limit', types: ['limit'] }],
  }),
  Component: YearSoFarTile,
});

export const approvalsWidget = defineWidget({
  id: 'money.approvals',
  isSample: true,
  needs: BUDGET,
  name: 'Waiting for a yes',
  sizes: ['2x1', '2x2', '1x2'],
  isParentsOnly: true,
  parse: noSettings,
  Component: ApprovalsTile,
});

export const decidedWidget = defineWidget({
  id: 'money.decided',
  isSample: true,
  needs: BUDGET,
  name: 'Decided',
  sizes: ['2x1', '2x2', '1x2'],
  isParentsOnly: true,
  parse: noSettings,
  Component: DecidedTile,
});

export const checkInWidget = defineWidget({
  id: 'money.checkin',
  isSample: true,
  needs: BUDGET,
  name: 'Monthly check-in',
  sizes: ['2x1', '1x1', '3x1'],
  isParentsOnly: true,
  parse: noSettings,
  Component: CheckInTile,
});
