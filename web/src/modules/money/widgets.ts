import { defineWidget, fieldSettings, noSettings } from '@/shared/board';
import { CategoryTile, LeftTile, PotsTile } from './BudgetTiles';
import type { CategorySettings, LeftSettings } from './BudgetTiles';
import { ComingTile, ReviewTile } from './LedgerTiles';
import { ApprovalsTile, BudgetTile, CheckInTile, DecidedTile, YearSoFarTile } from './MoneyTiles';
import type { YearSettings } from './MoneyTiles';
import { useBudget } from './useBudget';

// The budget's own tiles show what the server sends whoever is at the
// screen, so they go on any board. What the family asked to buy and the
// monthly sit-down are the parents' own.

export const budgetWidget = defineWidget({
  id: 'money.budget',
  name: "This month's budget",
  sizes: ['2x2', '2x3', '3x2', '1x3'],
  parse: noSettings,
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

function parseCategory(raw: unknown): CategorySettings {
  return {
    category:
      typeof raw === 'object' &&
      raw !== null &&
      'category' in raw &&
      typeof raw.category === 'string'
        ? raw.category
        : '',
  };
}

/**
Every category the server sends whoever is at this screen, as a tile a
parent can put on a board: a child's own money on their page.
*/
function useCategoryChoices() {
  return (useBudget().data?.categories ?? []).map((category) => ({
    id: category.id,
    label: category.name,
    settings: { category: category.id } satisfies CategorySettings,
  }));
}

export const categoryWidget = defineWidget({
  id: 'money.category',
  name: 'One budget category',
  sizes: ['2x1', '1x1', '3x1', '2x2'],
  parse: parseCategory,
  useChoices: useCategoryChoices,
  Component: CategoryTile,
});

export const leftWidget = defineWidget({
  id: 'money.left',
  name: 'Left to spend',
  sizes: ['2x1', '1x1', '2x2', '3x1'],
  ...fieldSettings<LeftSettings>({
    defaults: { follow: '' },
    fields: [
      {
        kind: 'follow',
        key: 'follow',
        label: 'Which part of the budget',
        description: 'Nothing picked is the whole budget.',
        types: ['limit'],
      },
    ],
  }),
  Component: LeftTile,
});

export const potsWidget = defineWidget({
  id: 'money.pots',
  name: 'Pots',
  sizes: ['2x2', '2x1', '1x2', '2x3'],
  parse: noSettings,
  Component: PotsTile,
});

// What is coming and what waits for a parent are the server's to send:
// "Transactions and bills" is the parents' until one of them gives it.

export const comingWidget = defineWidget({
  id: 'money.coming',
  name: 'Coming up',
  sizes: ['2x1', '2x2', '1x2', '2x3'],
  parse: noSettings,
  Component: ComingTile,
});

export const reviewWidget = defineWidget({
  id: 'money.review',
  name: 'To review',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  Component: ReviewTile,
});

export const approvalsWidget = defineWidget({
  id: 'money.approvals',
  name: 'Waiting for a yes',
  sizes: ['2x1', '2x2', '1x2'],
  isParentsOnly: true,
  parse: noSettings,
  Component: ApprovalsTile,
});

export const decidedWidget = defineWidget({
  id: 'money.decided',
  name: 'Decided',
  sizes: ['2x1', '2x2', '1x2'],
  isParentsOnly: true,
  parse: noSettings,
  Component: DecidedTile,
});

export const checkInWidget = defineWidget({
  id: 'money.checkin',
  name: 'Monthly check-in',
  sizes: ['2x1', '1x1', '3x1'],
  isParentsOnly: true,
  parse: noSettings,
  Component: CheckInTile,
});
