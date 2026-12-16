import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { MoneyCategoryKind } from '@/lib/wire';
import { renderAdmin } from '@/test/renderModule';
import { moneyCategoryKind } from '@/test/wireFixtures';
import { moneyModule } from './module';

const escrow = moneyCategoryKind({
  id: 'money.category.c-escrow',
  name: 'Home escrow',
  group: 'Home',
  is: 'building',
  byTarget: 'building',
  target: 'Due once a year',
});

describe('MoneyAdmin', () => {
  it.each<{ name: string; category: MoneyCategoryKind; shows: readonly string[] }>([
    {
      name: 'spending money, as its target says',
      category: moneyCategoryKind(),
      shows: ['Groceries', 'Everyday', 'Spending', 'Spent every month'],
    },
    {
      name: 'a sinking fund, as its target says',
      category: escrow,
      shows: ['Home escrow', 'Building up', 'Due once a year'],
    },
    {
      name: 'what a parent chose, whatever its target says',
      category: moneyCategoryKind({
        name: 'Rainy day',
        is: 'building',
        target: 'No target',
        chosen: 'building',
      }),
      shows: ['Rainy day', 'Building up', 'A parent said so'],
    },
  ])('lists $name', async ({ category, shows }) => {
    renderAdmin(moneyModule, 'money', {
      api: { 'GET /money/categories': () => ({ categories: [category] }) },
    });
    const [, row] = await screen.findAllByRole('row');
    for (const words of shows) expect(row).toHaveTextContent(words);
  });

  it('says a category builds up, and it is saved', async () => {
    const saved: unknown[] = [];
    let rainy = moneyCategoryKind({
      id: 'money.category.c-rainy',
      name: 'Rainy day',
      target: 'No target',
    });
    renderAdmin(moneyModule, 'money', {
      api: {
        'GET /money/categories': () => ({ categories: [rainy] }),
        'PUT /money/categories/{ref}/kind': ({ path, body }) => {
          saved.push([path['ref'], body]);
          rainy = { ...rainy, is: 'building', chosen: 'building' };
          return { categories: [rainy] };
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Rainy day' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Rainy day' }));
    const which = dialog.getByRole('combobox', { name: 'This category is' });
    expect(
      within(which).getByRole('option', { name: 'As its target says: Spending' }),
    ).toBeVisible();
    await userEvent.selectOptions(which, 'Building up');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await screen.findByRole('cell', { name: 'A parent said so' })).toBeVisible();
    expect(saved).toEqual([['c-rainy', { kind: 'building' }]]);
  });
});
