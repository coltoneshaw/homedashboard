import { defineWidget, fieldSettings, noSettings } from '@/shared/board';
import { ApprovalsTile, BudgetTile, CheckInTile, DecidedTile, YearSoFarTile } from './MoneyTiles';
import type { YearSettings } from './MoneyTiles';
import {
  KidBuysTile,
  KidClimbTile,
  KidDaysLeftTile,
  KidFamilyGoalsTile,
  KidGoalTile,
  KidKeptTile,
  KidLastTile,
  KidSpendingTile,
  KidStreakTile,
} from './KidMoneyTiles';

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
    fields: [{ kind: 'follow', key: 'follow', label: 'Which limit', kinds: ['limit'] }],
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

// A kid's own Money screen. Each tile reads GET /money/kid, which the server
// sends only to that kid; they sit on a person's board and never on the
// parents'.

function kidEmpty() {
  return { family: [], gone: 0, daysLeft: 0 };
}

const KID_EMPTY = { 'GET /money/kid': kidEmpty };

export const kidGoalWidget = defineWidget({
  id: 'money.kid.goal',
  needs: BUDGET,
  name: 'My saving goal',
  sizes: ['2x2', '2x1', '1x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidGoalTile,
});
export const kidSpendingWidget = defineWidget({
  id: 'money.kid.spending',
  needs: BUDGET,
  name: 'My spending money',
  sizes: ['2x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidSpendingTile,
});
export const kidStreakWidget = defineWidget({
  id: 'money.kid.streak',
  needs: BUDGET,
  name: 'Saving streak',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidStreakTile,
});
export const kidDaysWidget = defineWidget({
  id: 'money.kid.days',
  needs: BUDGET,
  name: 'Days left',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidDaysLeftTile,
});
export const kidClimbWidget = defineWidget({
  id: 'money.kid.climb',
  needs: BUDGET,
  name: 'My goal, month by month',
  sizes: ['2x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidClimbTile,
});
export const kidKeptWidget = defineWidget({
  id: 'money.kid.kept',
  needs: BUDGET,
  name: 'Spending money left over',
  sizes: ['2x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidKeptTile,
});
export const kidFamilyWidget = defineWidget({
  id: 'money.kid.family',
  needs: BUDGET,
  name: 'Our family goals',
  sizes: ['4x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidFamilyGoalsTile,
});
export const kidBuysWidget = defineWidget({
  id: 'money.kid.buys',
  needs: BUDGET,
  name: 'Buys this week',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidBuysTile,
});
export const kidLastWidget = defineWidget({
  id: 'money.kid.last',
  needs: BUDGET,
  name: 'Make it last',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Component: KidLastTile,
});
