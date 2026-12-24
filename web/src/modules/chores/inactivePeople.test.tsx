import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { refuse, renderAdmin } from '@/test/renderUi';
import {
  redemption,
  redemptionList,
  rewardShop,
  shopReward,
  starBank,
  starEntry,
  starLedger,
  starRules,
} from '@/test/wireFixtures';
import { choresModule } from './module';
import { byWords } from './widgets/shop';

// The seed family: Alex 1, Jo 2, Fi 3, Wren 4. The server leaves out the id of someone no longer active,
// and a screen may hold an id the family does not know: both draw without a face and never say "undefined".
const family = [
  { id: 1, name: 'Alex' },
  { id: 3, name: 'Fi' },
];

// A wire row as the server sends it for someone not active: the person's id left out, or one nobody holds.
function withoutPerson<T extends { personId?: number }>(row: T, personId: number | undefined): T {
  const { personId: _kept, ...rest } = row;
  return { ...rest, ...(personId !== undefined && { personId }) } as T;
}

describe('who made a choice, in words', () => {
  it.each([
    { what: 'both known, a kid choosing', last: { personId: 3, doneById: 3 }, words: ', by Fi' },
    {
      what: 'a parent choosing for a kid',
      last: { personId: 3, doneById: 1 },
      words: ', for Fi, by Alex',
    },
    { what: 'no chooser sent', last: { doneById: 1 }, words: '' },
    { what: 'a chooser the family does not hold', last: { personId: 99, doneById: 1 }, words: '' },
    { what: 'no doer sent', last: { personId: 3 }, words: ', by Fi' },
    {
      what: 'a doer the family does not hold',
      last: { personId: 3, doneById: 99 },
      words: ', by Fi',
    },
    { what: 'nothing sent', last: {}, words: '' },
  ])('$what', ({ last, words }) => {
    expect(byWords(last, family)).toBe(words);
  });
});

describe('the Rewards log when people are missing', () => {
  it.each([
    { what: 'no person', personId: undefined, doneById: undefined },
    { what: 'a person the family does not hold', personId: 99, doneById: 99 },
  ])('draws a choice with $what as Nobody, with no "undefined"', async ({ personId, doneById }) => {
    renderAdmin(choresModule, 'rewards', {
      api: {
        'GET /rewards': () => rewardShop({ rewards: [shopReward({ id: 1 })] }),
        'GET /stars': () => starBank(),
        'GET /stars/rules': () => starRules(),
        'GET /stars/ledger': () =>
          starLedger({
            entries: [starEntry({ id: 2, kind: 'earn', amount: 2, source: 'chore', note: '' })],
          }),
        'GET /rewards/redemptions': () =>
          redemptionList({
            redemptions: [
              {
                ...withoutPerson(
                  redemption({ id: 7, title: 'Pick the movie', cost: 15 }),
                  personId,
                ),
                ...(doneById !== undefined && { doneById }),
              },
            ],
          }),
        'POST /rewards/redemptions/{id}/refund': () => refuse(500, 'No.'),
      },
    });
    const row = await screen.findByRole('row', { name: /Pick the movie/ });
    expect(row).toHaveTextContent('Nobody');
    expect(row).not.toHaveTextContent('undefined');
    expect(row).not.toHaveTextContent(/by /);
  });

  it.each([
    { what: 'no person', personId: undefined },
    { what: 'a person the family does not hold', personId: 99 },
  ])('draws a ledger line with $what as Family', async ({ personId }) => {
    renderAdmin(choresModule, 'rewards', {
      api: {
        'GET /rewards': () => rewardShop({ rewards: [shopReward({ id: 1 })] }),
        'GET /stars': () => starBank(),
        'GET /stars/rules': () => starRules(),
        'GET /stars/ledger': () =>
          starLedger({
            entries: [
              withoutPerson(
                starEntry({ id: 2, kind: 'earn', amount: 2, source: 'chore', note: 'Bins' }),
                personId,
              ),
            ],
          }),
        'GET /rewards/redemptions': () => redemptionList({ redemptions: [] }),
      },
    });
    const row = await screen.findByRole('row', { name: /Earned.*Bins/ });
    expect(row).toHaveTextContent('Family');
    expect(row).not.toHaveTextContent('undefined');
  });
});
