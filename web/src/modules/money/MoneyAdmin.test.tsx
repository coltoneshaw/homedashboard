import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { MoneyCategoryKind } from '@/lib/wire';
import { refuse } from '@/test/stubApi';
import { renderAdmin } from '@/test/renderModule';
import { moneyCategoryKind } from '@/test/wireFixtures';
import { holdWrites } from '@/test/holdWrites';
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
    heading: string;
    shows: readonly string[];
  }>([
    {
      name: 'spending money, as its target says',
      category: moneyCategoryKind(),
      heading: 'Spending 1',
      shows: ['Groceries', 'Everyday', 'Automatic'],
    },
    {
      name: 'a sinking fund, as its target says',
      category: escrow,
      heading: 'Pots 1',
      shows: ['Home escrow', 'Automatic'],
    },
    {
      name: 'what a parent chose, whatever its target says',
      category: moneyCategoryKind({
        name: 'Rainy day',
        is: 'building',
        target: 'No target',
        chosen: 'building',
      }),
      heading: 'Pots 1',
      shows: ['Rainy day', 'A parent'],
    },
  ])('lists $name', async ({ category, heading, shows }) => {
    renderAdmin(moneyModule, 'money', {
      api: { 'GET /money/categories': () => ({ categories: [category] }) },
    });
    expect(await screen.findByRole('heading', { name: heading })).toBeVisible();
    const row = screen.getByRole('rowheader', { name: category.name });
    for (const words of shows) expect(row.parentElement).toHaveTextContent(words);
    expect(document.body.textContent).not.toMatch(/[$£€]\s?\d/);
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

  it.each<{ name: string; category: MoneyCategoryKind; button: string; kind: string }>([
    {
      name: 'spending money to the pots',
      category: moneyCategoryKind({ id: 'money.category.c-one', name: 'Gifts' }),
      button: 'To pots',
      kind: 'building',
    },
    {
      name: 'a pot its target made to spending',
      category: { ...escrow, id: 'money.category.c-one' },
      button: 'To spending',
      kind: 'spending',
    },
    {
      name: 'a pot a parent made back to what its target says',
      category: moneyCategoryKind({
        id: 'money.category.c-one',
        name: 'Gifts',
        is: 'building',
        chosen: 'building',
      }),
      button: 'To spending',
      kind: 'target',
    },
  ])('moves $name', async ({ category, button, kind }) => {
    const saved: unknown[] = [];
    renderAdmin(moneyModule, 'money', {
      api: {
        'GET /money/categories': () => ({ categories: [category] }),
        'PUT /money/categories/{ref}/kind': ({ path, body }) => {
          saved.push([path['ref'], body]);
          return { categories: [category] };
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: button }));
    await waitFor(() => {
      expect(saved).toEqual([['c-one', { kind }]]);
    });
  });

  it('two quick taps send one request, and a refusal is shown', async () => {
    let saves = 0;
    renderAdmin(moneyModule, 'money', {
      api: {
        'GET /money/categories': () => ({ categories: [moneyCategoryKind()] }),
        'PUT /money/categories/{ref}/kind': () => {
          saves += 1;
          return refuse(422, 'Not that one');
        },
      },
    });
    const { release } = holdWrites();
    const button = await screen.findByRole('button', { name: 'To pots' });
    await userEvent.click(button);
    await userEvent.click(button);
    release();
    expect(await screen.findByText('Not that one')).toBeVisible();
    expect(saves).toBe(1);
  });

  describe('Pot or spending?', () => {
    const quiet = moneyCategoryKind({
      id: 'money.category.c-escrow2',
      name: 'Car repairs',
      quiet: true,
      quietMonths: 4,
    });

    it.each([
      ['Pot', 'building'],
      ['Spending', 'spending'],
    ])('%s is saved as %s and the question goes', async (button, kind) => {
      const saved: unknown[] = [];
      let category = quiet;
      renderAdmin(moneyModule, 'money', {
        api: {
          'GET /money/categories': () => ({ categories: [category] }),
          'PUT /money/categories/{ref}/kind': ({ path, body }) => {
            saved.push([path['ref'], body]);
            category = { ...category, quiet: false, chosen: body.kind };
            return { categories: [category] };
          },
        },
      });
      expect(await screen.findByText('Nothing for 4 months')).toBeVisible();
      await userEvent.click(screen.getByRole('button', { name: button }));
      await waitFor(() => {
        expect(screen.queryByText('Nothing for 4 months')).not.toBeInTheDocument();
      });
      expect(saved).toEqual([['c-escrow2', { kind }]]);
    });

    it('keeps the question and shows the refusal', async () => {
      renderAdmin(moneyModule, 'money', {
        api: {
          'GET /money/categories': () => ({ categories: [quiet] }),
          'PUT /money/categories/{ref}/kind': () => refuse(422, 'Only a parent can say'),
        },
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Pot' }));
      expect(await screen.findByText('Only a parent can say')).toBeVisible();
      expect(screen.getByText('Nothing for 4 months')).toBeVisible();
    });

    it('is not drawn when nothing is quiet', async () => {
      renderAdmin(moneyModule, 'money', {
        api: { 'GET /money/categories': () => ({ categories: [moneyCategoryKind()] }) },
      });
      await screen.findByRole('rowheader', { name: 'Groceries' });
      expect(screen.queryByText('Pot or spending?')).not.toBeInTheDocument();
    });
  });
});
