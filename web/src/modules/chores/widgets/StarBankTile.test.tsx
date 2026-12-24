import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { personList, redemption, rewardShop, shopReward, starBank } from '@/test/wireFixtures';
import { refuse } from '@/test/stubApi';
import { renderUi, stubApi } from '@/test/renderUi';
import type { Stubs } from '@/test/stubApi';
import { StarBankTile } from './StarBankTile';

function draw(size: '1x1' | '2x1', api: Stubs = {}) {
  stubApi({
    'GET /session': () => refuse(401, 'none'),
    'GET /people': () => personList(),
    ...choresStubs(),
    'GET /stars': () => starBank({ balance: 41, addedThisWeek: 29, spentThisWeek: 12 }),
    ...api,
  });
  return renderUi(<StarBankTile settings={{}} size={size} />);
}

const { board, shop } = choresHousehold();

describe('StarBankTile', () => {
  it.each([
    {
      name: '1x1 says the bank, the week, last week and the next reward',
      size: '1x1' as const,
      seen: [
        'stars in the bank',
        '+29 this week, 12 spent',
        'Last week +14',
        'Enough for 3 of 4 rewards now',
        '3 more for A new book',
      ],
      unseen: ['Added this week'],
    },
    {
      name: '2x1 adds who added stars, what was last spent and what was won',
      size: '2x1' as const,
      seen: [
        'Added this week',
        'Spent Sunday',
        'Spin the wheel, 20 ★, by Fi',
        'Won: Pick the dinner',
        'Last week the family added 14 ★',
      ],
      unseen: [],
    },
  ])('$name', async ({ size, seen, unseen }) => {
    draw(size, {
      'GET /chores': () => board,
      'GET /rewards': () => rewardShop({ ...shop, rewards: shop.rewards, balance: 41 }),
    });
    expect(await screen.findByText('stars in the bank')).toBeVisible();
    for (const text of seen) expect(screen.getAllByText(text).length).toBeGreaterThan(0);
    for (const text of unseen) expect(screen.queryByText(text)).toBeNull();
  });

  it.each([
    {
      name: 'the cheapest reward out of reach is the next one',
      balance: 7,
      rewards: [
        shopReward({ id: 1, title: 'Pick the film', cost: 10, starsToGo: 3 }),
        shopReward({ id: 2, title: 'Stay up late', cost: 8, starsToGo: 1 }),
      ],
      seen: '1 more for Stay up late',
    },
    {
      name: 'enough for all says so and shows no next reward',
      balance: 50,
      rewards: [shopReward({ id: 1, title: 'Pick the film', cost: 10, starsToGo: 0 })],
      seen: 'Enough for all 1 rewards now',
    },
    {
      name: 'enough for some',
      balance: 9,
      rewards: [
        shopReward({ id: 1, title: 'Pick the film', cost: 10, starsToGo: 1 }),
        shopReward({ id: 2, title: 'Stay up late', cost: 8, starsToGo: 0 }),
      ],
      seen: 'Enough for 1 of 2 rewards now',
    },
    {
      name: 'the stars to go are the server count, whatever the balance',
      balance: 100,
      rewards: [shopReward({ id: 1, title: 'Pick the film', cost: 10, starsToGo: 4 })],
      seen: '4 more for Pick the film',
    },
  ])('$name', async ({ balance, rewards, seen }) => {
    draw('1x1', {
      'GET /stars': () => starBank({ balance, addedThisWeek: 3 }),
      'GET /rewards': () => rewardShop({ balance, rewards }),
    });
    expect(await screen.findByText(seen)).toBeVisible();
  });

  it('leaves out a spend that was given back, and a spend of nothing', async () => {
    draw('2x1', {
      'GET /stars': () => starBank({ balance: 5, addedThisWeek: 3, spentThisWeek: 0 }),
      'GET /rewards': () =>
        rewardShop({ lastRedemption: redemption({ isRefunded: true }), rewards: [] }),
    });
    expect(await screen.findByText('+3 this week')).toBeVisible();
    expect(screen.queryByText(/Spent /)).toBeNull();
  });

  it('shows the refusal when the bank cannot be read', async () => {
    draw('1x1', { 'GET /stars': () => refuse(500, 'The bank is closed.') });
    expect(await screen.findByText('The bank is closed.')).toBeVisible();
  });
});
