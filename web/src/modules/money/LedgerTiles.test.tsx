import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyBudget, moneyComing, moneyGroup, moneyReview, session } from '@/test/wireFixtures';
import { sentence } from '@/test/sentence';
import { ComingTile, WaitingSheet, WaitingTile } from './LedgerTiles';
import { DaysLeftTile } from './UsedTiles';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('Waiting for a parent', () => {
  it.each([
    ['1x1', false],
    ['2x1', true],
  ] as const)('at %s says what nothing means: %s', async (size, isExplained) => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () => moneyReview({ unapproved: 0, uncategorized: 0 }),
    });
    renderUi(<WaitingTile size={size} />);
    expect(await screen.findByText('Nothing waiting')).toBeInTheDocument();
    expect(screen.queryByText(/Nothing to approve/) !== null).toBe(isExplained);
  });

  it('draws the counts and the line when a category was left out', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () => moneyReview({ isMoreForParents: true }),
    });
    renderUi(<WaitingTile />);
    expect(await screen.findByText(sentence('6 to approve'))).toBeInTheDocument();
    expect(screen.getByText(/More for parents/)).toBeInTheDocument();
  });

  it('draws no link when the counts come without one', async () => {
    const { link: _link, linkLabel: _label, ...counts } = moneyReview();
    stubApi({ 'GET /session': parent, 'GET /money/review': () => counts });
    renderUi(<WaitingTile />);
    expect(await screen.findByText(sentence('6 to approve'))).toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });

  it.each([
    ['counts and a way in', moneyReview(), ['8', '6 to approve', '2 with no category']],
    [
      'nothing waiting',
      moneyReview({ unapproved: 0, uncategorized: 0, link: '' }),
      ['Nothing waiting'],
    ],
  ])('shows %s', async (_name, review, words) => {
    stubApi({ 'GET /session': parent, 'GET /money/review': () => review });
    renderUi(<WaitingTile />);
    for (const word of words) expect(await screen.findByText(sentence(word))).toBeInTheDocument();
  });

  it('links to the budget app', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/review': () => moneyReview() });
    renderUi(<WaitingTile />);
    expect(await screen.findByRole('link', { name: 'Open the budget' })).toHaveAttribute(
      'href',
      'https://budget.example/open',
    );
  });
});

describe('The Waiting sheet', () => {
  it('lists every waiting item with its reason', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () =>
        moneyReview({ items: waitingItems, unapproved: 3, uncategorized: 1 }),
    });
    renderUi(<WaitingSheet subject="open" onClose={() => undefined} />);
    expect(await screen.findByText('No category')).toBeInTheDocument();
    expect(screen.getAllByRole('listitem')).toHaveLength(waitingItems.length);
    expect(screen.getByRole('link', { name: 'Open the budget' })).toBeInTheDocument();
  });

  it('says so when nothing waits', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () => moneyReview({ items: [], unapproved: 0, uncategorized: 0 }),
    });
    renderUi(<WaitingSheet subject="open" onClose={() => undefined} />);
    expect(await screen.findByText('Nothing waiting')).toBeInTheDocument();
  });

  it('never says nothing waits to a reader who may not see it', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', role: 'kid', personId: 3 }),
      'GET /money/review': () => ({ isMoreForParents: true }),
    });
    renderUi(<WaitingSheet subject="open" onClose={() => undefined} />);
    expect(await screen.findByText('Only parents see what waits')).toBeInTheDocument();
    expect(screen.queryByText('Nothing waiting')).not.toBeInTheDocument();
  });
});

describe('Coming up', () => {
  it('draws the rows and the line when a category was left out', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/coming': () => moneyComing({ isMoreForParents: true }),
    });
    renderUi(<ComingTile />);
    expect(await screen.findByText('Water company')).toBeInTheDocument();
    expect(screen.getByText(/More for parents/)).toBeInTheDocument();
  });

  it('lists what is scheduled and marks money coming in', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/coming': () => moneyComing() });
    renderUi(<ComingTile />);
    expect(await screen.findByText('Water company')).toBeInTheDocument();
    expect(screen.getByText('Pay day')).toBeInTheDocument();
    expect(screen.getAllByText('Money in')).toHaveLength(1);
  });

  it('says so when nothing is coming', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/coming': () => moneyComing({ items: [] }) });
    renderUi(<ComingTile />);
    expect(await screen.findByText('Nothing coming')).toBeInTheDocument();
  });
});

/**
Who is at the screen, and what the server sends each of them: a parent
the answers, a kid with the page opened to them and the bare wall the same
answer without the ledger, where an absent member is not theirs to see.
*/
const readers = [
  ['a parent', parent],
  ['a kid with the page opened to them', () => session({ kind: 'pin', role: 'kid', personId: 3 })],
  ['the bare wall', () => session({ kind: 'none' })],
] as const;

describe.each(readers)('for %s without the ledger', (_name, who) => {
  it('Waiting for a parent says there is more, never that nothing waits', async () => {
    stubApi({
      'GET /session': who,
      'GET /money/review': () => ({ isMoreForParents: true }),
    });
    renderUi(<WaitingTile />);
    expect(await screen.findByText(/More for parents/)).toBeInTheDocument();
    expect(screen.queryByText('Nothing waiting')).not.toBeInTheDocument();
  });

  it('Coming up says there is more, never that nothing is coming', async () => {
    stubApi({
      'GET /session': who,
      'GET /money/coming': () => ({ until: '2026-12-27', isMoreForParents: true }),
    });
    renderUi(<ComingTile />);
    expect(await screen.findByText(/More for parents/)).toBeInTheDocument();
    expect(screen.queryByText('Nothing coming')).not.toBeInTheDocument();
  });
});

const waitingItems = [
  {
    id: 'w1',
    payee: 'Fuel',
    on: '2026-12-20',
    reason: 'uncategorized' as const,
    amountCents: 4200,
  },
  { id: 'w2', payee: 'Phone', on: '2026-12-18', reason: 'unapproved' as const, amountCents: 6500 },
  {
    id: 'w3',
    payee: 'Power',
    on: '2026-12-15',
    reason: 'amountChanged' as const,
    amountCents: 9000,
    previousAmountCents: 6500,
  },
  {
    id: 'w4',
    payee: 'Water',
    on: '2026-12-14',
    reason: 'amountChanged' as const,
    amountCents: 3000,
    previousAmountCents: 6500,
  },
];

describe('Waiting for a parent, as a list', () => {
  it('says why each one waits, with its amount', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () =>
        moneyReview({ items: waitingItems, unapproved: 3, uncategorized: 1 }),
    });
    renderUi(<WaitingTile size="2x2" />);
    expect(await screen.findByText('No category')).toBeInTheDocument();
    expect(screen.getByText('Not approved')).toBeInTheDocument();
    expect(screen.getByText('Bill went up from $65')).toBeInTheDocument();
    expect(screen.getByText('Bill went down from $65')).toBeInTheDocument();
    expect(screen.getByText('$90')).toBeInTheDocument();
  });

  it('sorts by amount and back by date', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () =>
        moneyReview({ items: waitingItems, unapproved: 3, uncategorized: 1 }),
    });
    renderUi(<WaitingTile size="2x2" />);
    await screen.findByText('Fuel');
    const payees = () => screen.getAllByRole('listitem').map((row) => row.textContent);
    expect(payees()[0]).toContain('Fuel');
    await userEvent.click(screen.getByRole('button', { name: 'Sort by amount' }));
    expect(payees()[0]).toContain('Power');
    await userEvent.click(screen.getByRole('button', { name: 'Sort by date' }));
    expect(payees()[0]).toContain('Fuel');
  });

  it('keeps the count at 1x1 and offers no sort', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () =>
        moneyReview({ items: waitingItems, unapproved: 3, uncategorized: 1 }),
    });
    renderUi(<WaitingTile size="1x1" />);
    expect(await screen.findByText(sentence('3 to approve'))).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Sort by amount' })).toBeNull();
  });
});

describe('Coming up amounts', () => {
  it('draws the amount in its own column for a parent', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/coming': () =>
        moneyComing({
          items: [
            {
              id: 'a',
              payee: 'Water company',
              on: '2026-12-15',
              category: 'Bills',
              every: 'monthly',
              isIncome: false,
              amountCents: 5400,
            },
          ],
        }),
    });
    renderUi(<ComingTile />);
    expect(await screen.findByText('$54')).toBeInTheDocument();
  });
});

describe('Days left, for a parent', () => {
  it('says what is left and about what a day', async () => {
    const total = moneyGroup({
      id: 'money.budget',
      name: 'The whole budget',
      percent: 61,
      amounts: { spentCents: 122_000, limitCents: 200_000 },
    });
    stubApi({
      'GET /session': parent,
      'GET /money/budget': () => moneyBudget({ total, perDayCents: 4600 }),
    });
    renderUi(<DaysLeftTile />);
    expect(await screen.findByText('$780 left, about $46 a day')).toBeInTheDocument();
  });
});

describe('Waiting for a parent, the foot line', () => {
  it.each([
    { name: 'more wait than are listed', unapproved: 8, uncategorized: 1, line: '+5 more' },
    { name: 'all of them are listed', unapproved: 3, uncategorized: 1, line: null },
  ])('says one count when $name', async ({ unapproved, uncategorized, line }) => {
    stubApi({
      'GET /session': parent,
      'GET /money/review': () => moneyReview({ items: waitingItems, unapproved, uncategorized }),
    });
    renderUi(<WaitingTile size="2x2" />);
    expect(await screen.findByRole('link', { name: 'Open the budget' })).toBeInTheDocument();
    if (line) expect(screen.getByText(line)).toBeInTheDocument();
    else expect(screen.queryByText(/more$/)).toBeNull();
    expect(screen.queryByText(/more in/)).toBeNull();
  });
});
