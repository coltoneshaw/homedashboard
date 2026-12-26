import { screen } from '@testing-library/react';
import type { ReactElement } from 'react';
import { describe, expect, it } from 'vitest';
import { NumbersHiddenContext } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyAccounts, moneyBudget, moneyReview, session } from '@/test/wireFixtures';
import { AccountsTile } from './AccountsTile';
import { FlowTile } from './FlowTile';
import { WaitingTile } from './LedgerTiles';
import { BudgetTile } from './LimitsTile';
import { SavingsTile } from './SavingsTile';
import { SpendCalendarTile, WentTile } from './SpendTiles';
import { BudgetUsedTile, DaysLeftTile } from './UsedTiles';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('the eye on Money: every big number hides with the screen', () => {
  it.each<{ name: string; tile: ReactElement; waitFor: string | RegExp }>([
    {
      name: 'Budget used',
      tile: <BudgetUsedTile settings={undefined} size="1x1" />,
      waitFor: 'used',
    },
    { name: 'Days left', tile: <DaysLeftTile />, waitFor: 'days to go' },
    {
      name: 'Spending day by day',
      tile: <SpendCalendarTile settings={undefined} size="2x1" />,
      waitFor: /^big days?$/,
    },
    {
      name: 'All savings',
      tile: <SavingsTile settings={undefined} size="2x1" />,
      waitFor: 'saved',
    },
    {
      name: 'Money in and out',
      tile: <FlowTile settings={undefined} size="2x1" />,
      waitFor: 'of what came in went out',
    },
    {
      name: 'Against the limits',
      tile: <BudgetTile settings={undefined} size="1x1" />,
      waitFor: 'of limit',
    },
    {
      name: 'Where the money went',
      tile: <WentTile settings={undefined} size="1x1" />,
      waitFor: 'of what was spent',
    },
    {
      name: 'Accounts net',
      tile: <AccountsTile settings={undefined} size="2x2" />,
      waitFor: 'net',
    },
  ])('$name', async ({ tile, waitFor }) => {
    stubApi({
      'GET /session': parent,
      'GET /money/budget': () =>
        moneyBudget({
          flow: { inOutPercent: 82, months: [{ month: '2026-12-01', inOutPercent: 82 }] },
        }),
      'GET /money/review': () => moneyReview({ unapproved: 3, uncategorized: 2 }),
      'GET /money/accounts': () => moneyAccounts(),
    });
    renderUi(<NumbersHiddenContext value={true}>{tile}</NumbersHiddenContext>);
    const marks = await screen.findAllByRole('img', { name: 'Hidden' });
    expect(marks.length).toBeGreaterThan(0);
    expect(screen.queryByText(waitFor)).toBeInTheDocument();
  });

  it('Waiting', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () => moneyReview({ unapproved: 3, uncategorized: 2 }),
    });
    renderUi(
      <NumbersHiddenContext value={true}>
        <WaitingTile size="2x1" />
      </NumbersHiddenContext>,
    );
    const marks = await screen.findAllByRole('img', { name: 'Hidden' });
    expect(marks.length).toBeGreaterThan(0);
  });
});
