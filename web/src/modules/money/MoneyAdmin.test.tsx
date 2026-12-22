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
  it.each<{
    name: string;
    category: MoneyCategoryKind;
    shows: readonly string[];
  }>([
    {
      name: 'spending money, as its target says',
      category: moneyCategoryKind(),
      shows: ['Groceries', 'Everyday', 'Spending', 'Automatic: Spent every month'],
    },
    {
      name: 'a sinking fund, as its target says',
      category: escrow,
      shows: ['Home escrow', 'Building up', 'Automatic: Due once a year'],
    },
    {
      name: 'what a parent chose, whatever its target says',
      category: moneyCategoryKind({
        name: 'Rainy day',
        is: 'building',
        target: 'No target',
        chosen: 'building',
      }),
      shows: ['Rainy day', 'Building up', 'A parent'],
    },
  ])('lists $name', async ({ category, shows }) => {
    renderAdmin(moneyModule, 'money', {
      api: { 'GET /money/categories': () => ({ categories: [category] }) },
    });
    const [, row] = await screen.findAllByRole('row');
    for (const words of shows) expect(row).toHaveTextContent(words);
  });

  it('explains what spending and building up mean, with no amount', async () => {
    renderAdmin(moneyModule, 'money', {
      api: {
        'GET /money/categories': () => ({ categories: [moneyCategoryKind()] }),
      },
    });
    await screen.findByRole('rowheader', { name: 'Groceries' });
    expect(screen.getByText(/is money for this month/)).toBeVisible();
    expect(screen.getByText(/is a pot that grows from month to month/)).toBeVisible();
    expect(document.body.textContent).not.toMatch(/[$£€]\s?\d/);
  });

  // The answer starts but never finishes, so the page stays loading.
  it('shows it is loading, with the meanings already visible', async () => {
    renderAdmin(moneyModule, 'money', {
      api: { 'GET /money/categories': () => new Response(new ReadableStream()) },
    });
    expect(await screen.findByLabelText('Loading')).toBeVisible();
    expect(screen.getByText(/is money for this month/)).toBeVisible();
    expect(screen.getByText(/is a pot that grows from month to month/)).toBeVisible();
  });

  it('says so when there are no categories', async () => {
    renderAdmin(moneyModule, 'money', {
      api: { 'GET /money/categories': () => ({ categories: [] }) },
    });
    expect(await screen.findByText(/No categories yet/)).toBeVisible();
  });

  it('says so when the categories cannot be loaded', async () => {
    renderAdmin(moneyModule, 'money', {
      api: {
        'GET /money/categories': () => {
          throw new Error('no budget');
        },
      },
    });
    expect(await screen.findByText("Could not load the budget's categories")).toBeVisible();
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
    expect(within(which).getByRole('option', { name: 'Automatic: Spending' })).toBeVisible();
    await userEvent.selectOptions(which, 'Building up');
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await screen.findByRole('cell', { name: 'A parent' })).toBeVisible();
    expect(saved).toEqual([['c-rainy', { kind: 'building' }]]);
  });
});
