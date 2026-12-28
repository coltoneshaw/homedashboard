import { screen, waitFor } from '@testing-library/react';
import type { ComponentType } from 'react';
import { describe, expect, it } from 'vitest';
import { NumbersHiddenContext } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  moneyAccounts,
  moneyBudget,
  moneyCheckin,
  moneyComing,
  moneyFlowMonth,
  moneyReview,
  session,
} from '@/test/wireFixtures';
import { AccountsTile } from './AccountsTile';
import { CheckinSheet } from './CheckinSheet';
import { CheckinTile } from './CheckinTile';
import { FlowTile } from './FlowTile';
import { ComingTile, WaitingSheet, WaitingTile } from './LedgerTiles';
import { BudgetSheet, BudgetTile } from './LimitsTile';
import { SavingsTile } from './SavingsTile';
import { SpendCalendarTile, WentTile } from './SpendTiles';
import { BudgetUsedTile, DaysLeftTile } from './UsedTiles';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

type Tile = ComponentType<{ settings?: undefined; size?: TileSize }>;

/**
Dates and times are not figures: a weekday and day of the month, or a month and day. Neither is the place in a walk: "Step 2 of 4".
*/
const DATE =
  /Step \d+ of \d+|(?:Mon|Tue|Wed|Thu|Fri|Sat|Sun)\w*,? \d+|(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]* \d+/g;

const open = (Sheet: ComponentType<{ subject: string; onClose: () => void }>): Tile =>
  function Opened() {
    return <Sheet subject="open" onClose={() => undefined} />;
  };

const tiles: { name: string; Tile: Tile; sizes: TileSize[]; numbers: string[]; wait: string }[] = [
  {
    name: 'Budget used',
    Tile: BudgetUsedTile as Tile,
    sizes: ['1x1', '2x1', '2x2'],
    numbers: ['39%', '136%', '17 days'],
    wait: 'Budget used',
  },
  { name: 'Days left', Tile: DaysLeftTile as Tile, sizes: ['1x1'], numbers: [], wait: 'Days left' },
  {
    name: 'Against the limits',
    Tile: BudgetTile as Tile,
    sizes: ['1x1', '2x1', '2x2'],
    numbers: ['132%', '72%', '1 over'],
    wait: 'Against the limits',
  },
  {
    name: 'Spending day by day',
    Tile: SpendCalendarTile as Tile,
    sizes: ['1x1', '2x1', '2x2'],
    numbers: [],
    wait: 'Spending day by day',
  },
  {
    name: 'Where the money went',
    Tile: WentTile as Tile,
    sizes: ['1x1', '2x1', '2x2'],
    numbers: ['70%', '30%'],
    wait: 'Where the money went',
  },
  {
    name: 'All savings',
    Tile: SavingsTile as Tile,
    sizes: ['1x1', '2x1'],
    numbers: ['42%', '4 points'],
    wait: 'All savings',
  },
  {
    name: 'Accounts',
    Tile: ({ size = '2x1' }) => <AccountsTile settings={{ shown: [] }} size={size} />,
    sizes: ['2x1', '2x2'],
    numbers: [],
    wait: 'Accounts',
  },
  {
    name: 'Money in and out',
    Tile: FlowTile as Tile,
    sizes: ['1x1', '2x1'],
    numbers: ['82%', '+$500', '$1,921', '+$1.9k'],
    wait: 'Money in and out',
  },
  {
    name: 'Waiting',
    Tile: WaitingTile as Tile,
    sizes: ['1x1', '2x1'],
    numbers: ['3 to approve', '2 with no category'],
    wait: 'Waiting for a parent',
  },
  {
    name: 'Check-in',
    Tile: CheckinTile as Tile,
    sizes: ['1x1', '2x1'],
    numbers: ['4 steps'],
    wait: 'Check-in',
  },
  {
    name: 'Coming up',
    Tile: ComingTile as Tile,
    sizes: ['2x1', '2x2'],
    numbers: [],
    wait: 'Coming up',
  },
  {
    name: 'Limits sheet',
    Tile: open(BudgetSheet),
    sizes: ['1x1'],
    numbers: ['132%', '72%'],
    wait: 'Against the limits',
  },
  {
    name: 'Waiting sheet',
    Tile: open(WaitingSheet),
    sizes: ['1x1'],
    numbers: [],
    wait: 'Waiting for a parent',
  },
  {
    name: 'Check-in sheet',
    Tile: open(CheckinSheet),
    sizes: ['1x1'],
    numbers: [],
    wait: 'Check-in',
  },
];

const rows = tiles.flatMap((row) => row.sizes.map((size) => ({ ...row, size })));

describe('the eye on Money: every figure hides with the screen', () => {
  it.each(rows)('$name at $size', async ({ Tile, size, numbers, wait }) => {
    stubApi({
      'GET /session': parent,
      'GET /money/budget': () =>
        moneyBudget({
          flow: {
            inOutPercent: 82,
            months: [
              moneyFlowMonth({
                month: '2026-10-01',
                inOutPercent: 90,
                inCents: 500_000,
                outCents: 450_000,
              }),
              moneyFlowMonth({
                month: '2026-11-01',
                inOutPercent: 80,
                inCents: 600_000,
                outCents: 480_000,
              }),
              moneyFlowMonth({
                month: '2026-12-01',
                inOutPercent: 82,
                inCents: 592_100,
                outCents: 400_000,
              }),
            ],
          },
        }),
      'GET /money/review': () => moneyReview({ unapproved: 3, uncategorized: 2 }),
      'GET /money/accounts': () => moneyAccounts(),
      'GET /money/coming': () => moneyComing(),
      'GET /money/checkin': () => moneyCheckin(),
    });
    renderUi(
      <NumbersHiddenContext value={true}>
        <Tile settings={undefined} size={size} />
      </NumbersHiddenContext>,
    );
    await waitFor(() => {
      expect(screen.getByText(wait)).toBeInTheDocument();
    });
    // The tile names itself while it loads: give the stubbed answer time to be drawn.
    await new Promise((resolve) => {
      setTimeout(resolve, 200);
    });
    const page = document.body.cloneNode(true) as HTMLElement;
    for (const style of page.querySelectorAll('style')) style.remove();
    const text = page.textContent;
    for (const own of numbers) expect(text).not.toContain(own);
    // A part of the sheet that is another module's asks for what this test does not stub.
    const rest = text
      .replaceAll(DATE, '')
      .replaceAll(/unexpected request: GET \/api\/v1\/\w+/g, '');
    expect(rest).not.toMatch(/\d/);
  });
});
