import { defineSheet, defineWidget, fieldSettings, noSettings } from '@/shared/board';
import { CheckinSheet } from './CheckinSheet';
import { CHECKIN_SHEET } from './checkinNames';
import { CheckinTile } from './CheckinTile';
import { FlowTile } from './FlowTile';
import { parseLinkedBudget } from './linkedBudget';
import { useLinkedBudgetChoices } from './useMoneyKinds';
import { LinkedBudgetTile } from './LinkedBudgetTile';
import { ComingTile, WAITING_SHEET, WaitingSheet, WaitingTile } from './LedgerTiles';
import { BUDGET_SHEET, BudgetSheet, BudgetTile } from './LimitsTile';
import {
  BudgetPreview,
  CheckinPreview,
  BudgetUsedPreview,
  ComingPreview,
  DaysLeftPreview,
  FlowPreview,
  KidBuysPreview,
  KidClimbPreview,
  KidDaysPreview,
  KidFamilyPreview,
  KidGoalPreview,
  KidKeptPreview,
  KidLastPreview,
  KidSpendingPreview,
  KidStreakPreview,
  LinkedBudgetPreview,
  AccountsPreview,
  SavingsPreview,
  SpendCalendarPreview,
  WaitingPreview,
  WentPreview,
  YearPreview,
} from './MoneyPreviews';
import { YearSoFarTile } from './MoneyTiles';
import type { YearSettings } from './MoneyTiles';
import { AccountsTile } from './AccountsTile';
import { AccountsSettingsPanel } from './AccountsSettingsPanel';
import { parseAccounts } from './accountsSettings';
import { SavingsTile } from './SavingsTile';
import { SpendCalendarTile, WentTile } from './SpendTiles';
import { BudgetUsedTile, DaysLeftTile } from './UsedTiles';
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

// The family's budget tiles are for the parents: they are offered only on a
// parents' board, so a child's gallery lists the child's own tiles below. The
// server still sends each reader only what a parent has let them see. Money
// declares no goal tile: a board that wants one names the goals module's
// `goals.goal` by id.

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
    goals: [],
    biggestDays: [],
    isMoreForParents: false,
  }),
};

export const budgetUsedWidget = defineWidget({
  id: 'money.used',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Budget used',
  sizes: ['1x1', '2x1', '2x2'],
  parse: noSettings,
  emptyState: nothingSpent,
  Preview: BudgetUsedPreview,
  Component: BudgetUsedTile,
});

export const daysLeftWidget = defineWidget({
  id: 'money.days',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Days left',
  sizes: ['1x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Preview: DaysLeftPreview,
  Component: DaysLeftTile,
});

export const budgetWidget = defineWidget({
  id: 'money.budget',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Against the limits',
  sizes: ['2x2', '2x1', '1x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Preview: BudgetPreview,
  Component: BudgetTile,
});

/**
One category: what is left of it and what was spent. A project's Board menu
places it (settings {ref}, the budget app's own id), and a parent may add one
for any category from the gallery.
*/
export const linkedBudgetWidget = defineWidget({
  id: 'money.linked',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Linked budget',
  sizes: ['2x1'],
  parse: parseLinkedBudget,
  useChoices: useLinkedBudgetChoices,
  Preview: LinkedBudgetPreview,
  Component: LinkedBudgetTile,
});

export const budgetSheet = defineSheet({ id: BUDGET_SHEET, Component: BudgetSheet });

export const checkinSheet = defineSheet({ id: CHECKIN_SHEET, Component: CheckinSheet });

export const waitingSheet = defineSheet({ id: WAITING_SHEET, Component: WaitingSheet });

export const yearSoFarWidget = defineWidget({
  id: 'money.year',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'How the year is going',
  sizes: ['2x1', '3x1', '1x1'],
  ...fieldSettings<YearSettings>({
    defaults: { follow: '' },
    fields: [{ kind: 'follow', key: 'follow', label: 'Which limit', tags: ['limit'] }],
  }),
  Preview: YearPreview,
  Component: YearSoFarTile,
});

export const spendCalendarWidget = defineWidget({
  id: 'money.spending',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Spending day by day',
  sizes: ['2x2', '2x1', '1x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Preview: SpendCalendarPreview,
  Component: SpendCalendarTile,
});

export const wentWidget = defineWidget({
  id: 'money.went',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Where the money went',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  emptyState: nothingSpent,
  Preview: WentPreview,
  Component: WentTile,
});

export const savingsWidget = defineWidget({
  id: 'money.savings',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'All savings',
  sizes: ['2x1', '1x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Preview: SavingsPreview,
  Component: SavingsTile,
});

export const accountsWidget = defineWidget({
  id: 'money.accounts',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Accounts',
  sizes: ['2x2', '2x1'],
  parse: parseAccounts,
  Settings: AccountsSettingsPanel,
  emptyState: {
    'GET /money/accounts': () => ({ accounts: [], isMoreForParents: false }),
  },
  Preview: AccountsPreview,
  Component: AccountsTile,
});

export const flowWidget = defineWidget({
  id: 'money.flow',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Money in and out',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: nothingSpent,
  Preview: FlowPreview,
  Component: FlowTile,
});

export const waitingWidget = defineWidget({
  id: 'money.waiting',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Waiting for a parent',
  notices: ['money.waiting'],
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: {
    'GET /money/review': () => ({
      unapproved: 0,
      uncategorized: 0,
      app: '',
      link: '',
      linkLabel: '',
      isMoreForParents: false,
    }),
  },
  Preview: WaitingPreview,
  Component: WaitingTile,
});

export const checkinWidget = defineWidget({
  id: 'money.checkin',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Monthly check-in',
  notices: ['money.checkin'],
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: {
    'GET /money/checkin': () => ({
      month: '2026-11',
      steps: ['goals', 'budget', 'savings', 'waiting'],
      notes: [],
      last: [],
      finished: false,
      readOnly: false,
      due: true,
    }),
  },
  Preview: CheckinPreview,
  Component: CheckinTile,
});

export const comingWidget = defineWidget({
  id: 'money.coming',
  isParentsOnly: true,
  needs: BUDGET,
  name: 'Coming up',
  sizes: ['2x1', '2x2'],
  parse: noSettings,
  emptyState: {
    'GET /money/coming': () => ({ until: '2026-12-14', items: [], isMoreForParents: false }),
  },
  Preview: ComingPreview,
  Component: ComingTile,
});

// A kid's own Money screen. Each tile reads GET /money/kid, which the server
// sends only to that kid; they sit on a person's board and never on the
// parents'.

function kidEmpty() {
  return { family: [], gone: 0, daysLeft: 0 };
}

const KID_EMPTY = { 'GET /money/kid': kidEmpty };

export const kidGoalWidget = defineWidget({
  id: 'money.kidGoal',
  needs: BUDGET,
  name: 'My saving goal',
  sizes: ['2x2', '2x1', '1x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidGoalPreview,
  Component: KidGoalTile,
});
export const kidSpendingWidget = defineWidget({
  id: 'money.kidSpending',
  needs: BUDGET,
  name: 'My spending money',
  sizes: ['2x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidSpendingPreview,
  Component: KidSpendingTile,
});
export const kidStreakWidget = defineWidget({
  id: 'money.kidStreak',
  needs: BUDGET,
  name: 'Saving streak',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidStreakPreview,
  Component: KidStreakTile,
});
export const kidDaysWidget = defineWidget({
  id: 'money.kidDays',
  needs: BUDGET,
  name: 'Days left',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidDaysPreview,
  Component: KidDaysLeftTile,
});
export const kidClimbWidget = defineWidget({
  id: 'money.kidClimb',
  needs: BUDGET,
  name: 'My goal, month by month',
  sizes: ['2x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidClimbPreview,
  Component: KidClimbTile,
});
export const kidKeptWidget = defineWidget({
  id: 'money.kidKept',
  needs: BUDGET,
  name: 'Spending money left over',
  sizes: ['2x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidKeptPreview,
  Component: KidKeptTile,
});
export const kidFamilyWidget = defineWidget({
  id: 'money.kidFamily',
  needs: BUDGET,
  name: 'Our family goals',
  sizes: ['4x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidFamilyPreview,
  Component: KidFamilyGoalsTile,
});
export const kidBuysWidget = defineWidget({
  id: 'money.kidBuys',
  needs: BUDGET,
  name: 'Buys this week',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidBuysPreview,
  Component: KidBuysTile,
});
export const kidLastWidget = defineWidget({
  id: 'money.kidLast',
  needs: BUDGET,
  name: 'Make it last',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: KID_EMPTY,
  Preview: KidLastPreview,
  Component: KidLastTile,
});
