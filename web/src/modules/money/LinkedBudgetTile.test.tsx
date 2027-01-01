import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { MoneyCategoryMoney } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { parseLinkedBudget } from './linkedBudget';
import { LinkedBudgetTile } from './LinkedBudgetTile';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
const rooms = { id: 'money.category.c1', name: "Kids' rooms" };

describe('a linked budget', () => {
  it.each<{ name: string; category: MoneyCategoryMoney; shows: readonly string[]; bar?: string }>([
    {
      name: 'what is left of a limit, what it is out of and what was spent',
      category: {
        ...rooms,
        kind: 'limit',
        leftCents: 41_500,
        spentCents: 18_500,
        limitCents: 60_000,
      },
      shows: ['$415', 'left', '$600', '$185', "Kids' rooms"],
      bar: "Kids' rooms: 31 percent of its budget",
    },
    {
      name: 'an overspent limit as over',
      category: {
        ...rooms,
        kind: 'limit',
        leftCents: -5000,
        spentCents: 65_000,
        limitCents: 60_000,
      },
      shows: ['$50', 'over', '$650'],
      bar: "Kids' rooms: 108 percent of its budget",
    },
    {
      name: 'what a pot holds of its target',
      category: {
        ...rooms,
        kind: 'pot',
        leftCents: 30_000,
        savedCents: 30_000,
        targetCents: 120_000,
      },
      shows: ['$300', 'saved', '$1,200'],
      bar: "Kids' rooms: 25 percent of its target",
    },
    {
      name: 'a pot with no target, with no bar',
      category: { ...rooms, kind: 'pot', leftCents: 30_000, savedCents: 30_000 },
      shows: ['$300', 'saved'],
    },
  ])('shows $name', async ({ category, shows, bar }) => {
    stubApi({ 'GET /session': parent, 'GET /money/categories/{ref}': () => category });
    renderUi(<LinkedBudgetTile settings={{ ref: 'c1' }} size="2x1" />);
    for (const text of shows) expect(await screen.findByText(text, { exact: false })).toBeVisible();
    if (bar === undefined) expect(screen.queryByRole('img', { name: /percent of/ })).toBeNull();
    else expect(screen.getByRole('img', { name: bar })).toBeVisible();
  });

  it.each([
    { raw: { ref: 'c1' }, ref: 'c1' },
    { raw: { ref: 7 }, ref: '' },
    { raw: undefined, ref: '' },
    { raw: { ref: 'x'.repeat(101) }, ref: '' },
  ])('keeps $raw as $ref', ({ raw, ref }) => {
    expect(parseLinkedBudget(raw)).toEqual({ ref });
  });
});
