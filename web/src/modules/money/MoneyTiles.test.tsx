import { screen } from '@testing-library/react';
import type { ReactElement } from 'react';
import { describe, expect, it } from 'vitest';
import type { MoneyBudget, MoneyComing, MoneyReview } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyBudget, moneyCategory, moneyComing, moneyReview } from '@/test/wireFixtures';
import { LeftTile, PotsTile } from './BudgetTiles';
import { ComingTile, ReviewTile } from './LedgerTiles';

interface Answers {
  budget?: MoneyBudget;
  coming?: MoneyComing;
  review?: MoneyReview;
}

/**
One tile over a server that sends this reader these answers.
*/
function open(
  tile: ReactElement,
  { budget = moneyBudget(), coming = moneyComing(), review = moneyReview() }: Answers = {},
) {
  stubApi({
    'GET /money/budget': () => budget,
    'GET /money/coming': () => coming,
    'GET /money/review': () => review,
  });
  renderUi(tile);
}

const tiles = {
  left: <LeftTile settings={{ follow: '' }} size="2x1" />,
  pots: <PotsTile settings={undefined} size="2x2" />,
  coming: <ComingTile settings={undefined} size="2x2" />,
  review: <ReviewTile />,
} as const;

describe('the Money tiles', () => {
  it.each<{
    name: string;
    answers: Answers;
    tile: keyof typeof tiles;
    shows: readonly string[];
    hides?: readonly string[];
  }>([
    {
      name: 'left to spend is the whole budget against the month',
      answers: {},
      tile: 'left',
      shows: ['39% left', 'The whole budget · Going fast'],
    },
    {
      name: 'left to spend says when nothing is left',
      answers: {
        budget: moneyBudget({
          total: { id: 'money.budget', name: 'The whole budget', percent: 104, months: [] },
        }),
      },
      tile: 'left',
      shows: ['The whole budget · Nothing left this month'],
    },
    {
      name: 'pots, the nearest first',
      answers: {
        budget: moneyBudget({
          categories: [
            moneyCategory({
              id: 'money.category.c-camp',
              name: 'Summer camp',
              kind: 'pot',
              percent: 42,
            }),
            moneyCategory({
              id: 'money.category.c-rainy',
              name: 'Emergency fund',
              kind: 'pot',
              percent: 100,
            }),
          ],
        }),
      },
      tile: 'pots',
      shows: ['Emergency fund', 'Reached', 'Summer camp', '42% of the way'],
    },
    {
      name: 'coming up says who and when, never how much',
      answers: {},
      tile: 'coming',
      shows: ['Work', 'Tomorrow', 'Coming in', 'Rent', 'Friday', 'Every month · Home'],
    },
    {
      name: 'coming up with nothing scheduled, or nothing given to this reader',
      answers: { coming: moneyComing({ items: [] }) },
      tile: 'coming',
      shows: ['Nothing scheduled'],
    },
    {
      name: 'to review counts what waits, and links to the app',
      answers: {},
      tile: 'review',
      shows: [
        '3 things to look at',
        '2 transactions to approve',
        '1 transaction without a category',
        'Open in YNAB',
      ],
    },
    {
      name: 'to review with nothing waiting, and the budget never read',
      answers: {
        review: moneyReview({ unapproved: 0, uncategorized: 0, app: '', link: '', linkLabel: '' }),
      },
      tile: 'review',
      shows: ['All caught up'],
      hides: ['Open in'],
    },
  ])('$name', async ({ answers, tile, shows, hides = [] }) => {
    open(tiles[tile], answers);
    for (const words of shows)
      expect(await screen.findByText(words, { exact: false })).toBeVisible();
    for (const words of hides) expect(screen.queryByText(words, { exact: false })).toBeNull();
  });

  it('links to the budget app in a new tab', async () => {
    open(tiles.review);
    const link = await screen.findByRole('link', { name: 'Open in YNAB' });
    expect(link).toHaveAttribute('href', 'https://app.ynab.com/family/budget');
    expect(link).toHaveAttribute('target', '_blank');
  });
});
