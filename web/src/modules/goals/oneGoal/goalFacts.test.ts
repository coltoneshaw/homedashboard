import { describe, expect, it } from 'vitest';
import { goalPerson } from '@/test/wireFixtures';
import { inUnits, leftWords, whoseWords } from './goalFacts';

describe('inUnits', () => {
  // The words on screen for an amount: no trailing zeros, to the places the unit shows.
  it.each([
    { milli: 12_000, decimals: 0, said: '12' },
    { milli: 0, decimals: 0, said: '0' },
    { milli: 0, decimals: 2, said: '0' },
    { milli: 3200, decimals: 1, said: '3.2' },
    { milli: 3200, decimals: 2, said: '3.2' },
    { milli: 3000, decimals: 2, said: '3' },
    { milli: 3140, decimals: 2, said: '3.14' },
    { milli: 3146, decimals: 2, said: '3.15' },
    { milli: 3141, decimals: 3, said: '3.141' },
    { milli: 2500, decimals: 0, said: '3' },
    { milli: 1500, decimals: 0, said: '2' },
    { milli: 1499, decimals: 0, said: '1' },
    { milli: 4, decimals: 2, said: '0' },
    { milli: 1_234_567_000, decimals: 0, said: '1234567' },
    { milli: -4000, decimals: 0, said: '-4' },
    { milli: -3200, decimals: 1, said: '-3.2' },
    // The one change: a half rounds away from zero both ways, as the server does (it was -2).
    { milli: -2500, decimals: 0, said: '-3' },
  ])('says $milli to $decimals places as $said', ({ milli, decimals, said }) => {
    expect(inUnits(milli, decimals)).toBe(said);
  });
});

const people = [
  { id: 1, name: 'Alex' },
  { id: 4, name: 'Wren' },
];

describe('whoseWords', () => {
  // The whole family only for a goal of the household; a person's goal whose owners left names nobody.
  it.each([
    { audience: 'household' as const, ownerIds: [], said: 'For the whole family' },
    { audience: 'people' as const, ownerIds: [1, 4], said: 'For Alex and Wren' },
    { audience: 'people' as const, ownerIds: [9], said: undefined },
    { audience: 'people' as const, ownerIds: [], said: undefined },
  ])('says $said for $audience $ownerIds', ({ audience, ownerIds, said }) => {
    expect(whoseWords({ audience, ownerIds }, people)).toBe(said);
  });
});

describe('leftWords', () => {
  // One line for each owner who left, with the day; a supporter who left and one still on say nothing.
  it.each([
    {
      left: [goalPerson({ personId: 4, name: 'Wren', role: 'owner', leftOn: '2026-12-27' })],
      said: ["Wren's track ended Dec 27"],
    },
    { left: [goalPerson({ personId: 4, name: 'Wren', role: 'owner' })], said: [] },
    {
      left: [goalPerson({ personId: 4, name: 'Wren', role: 'support', leftOn: '2026-12-27' })],
      said: [],
    },
    {
      left: [
        goalPerson({ personId: 1, name: 'Alex', role: 'owner', leftOn: '2026-11-02' }),
        goalPerson({ personId: 4, name: 'Wren', role: 'owner', leftOn: '2026-12-27' }),
      ],
      said: ["Alex's track ended Nov 2", "Wren's track ended Dec 27"],
    },
  ])('says $said', ({ left, said }) => {
    expect(leftWords({ people: left })).toEqual(said);
  });
});
