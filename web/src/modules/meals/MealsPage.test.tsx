import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderModule } from '@/test/renderUi';
import type { stubApi } from '@/test/renderUi';
import { planStub, recipeDay } from '@/test/mealsPlan';
import {
  mealGroceryItem,
  mealGroceryList,
  mealStockItem,
  mealStockList,
} from '@/test/wireFixtures';
import { mealsModule } from './module';

// The dinners, the grocery list and what is in the house come from the server.
function show(extra: Parameters<typeof stubApi>[0] = {}) {
  renderModule(mealsModule, {
    at: '/meals',
    api: {
      'GET /meals/plan': planStub({ 0: recipeDay() }),
      'GET /meals/groceries': () =>
        mealGroceryList([
          mealGroceryItem({ name: 'Milk' }),
          mealGroceryItem({ id: 2, name: 'Buns', store: 'Costco' }),
        ]),
      'GET /meals/stock': () =>
        mealStockList([mealStockItem({ id: 3, name: 'Chicken soup', count: 1 })]),
      ...extra,
    },
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('MealsPage', () => {
  it('shows the week of dinners, the groceries by store and the freezer', async () => {
    show();
    expect(await screen.findByRole('heading', { name: 'Pasta bake' })).toBeVisible();
    expect(screen.getAllByText('Not planned yet').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Costco').length).toBeGreaterThan(0);
    expect(screen.getByText('2 to get')).toBeVisible();
    expect(screen.getByText('Meals in stock')).toBeVisible();
  });

  it('takes a meal out of the freezer', async () => {
    let left = 1;
    show({
      'GET /meals/stock': () =>
        mealStockList(
          left > 0 ? [mealStockItem({ id: 3, name: 'Chicken soup', count: left })] : [],
        ),
      'PUT /meals/stock/{id}/count': () => {
        left = 0;
        return mealStockItem({ id: 3, name: 'Chicken soup', count: 0 });
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Use one Chicken soup' }));
    await waitFor(() => {
      expect(screen.queryByText('Chicken soup')).not.toBeInTheDocument();
    });
  });

  it('adds a meal we have from the + in the stock tile', async () => {
    const sent: unknown[] = [];
    show({
      'POST /meals/stock': ({ body }) => {
        sent.push(body);
        return mealStockItem({ id: 9, name: body.name, count: 1 });
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a meal we have' }));
    const form = await screen.findByRole('dialog', { name: 'Add a meal we have' });
    await userEvent.type(within(form).getByRole('textbox', { name: /Meal we have/ }), 'Lasagna');
    await userEvent.click(within(form).getByRole('button', { name: 'Add' }));
    await waitFor(() => {
      expect(sent).toEqual([{ name: 'Lasagna', isMeal: true }]);
    });
  });

  it('opens the whole grocery list from "+N more" on the page itself', async () => {
    // jsdom has no layout: every box is 80 tall and each row 40, so two rows fit.
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(80);
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement,
    ) {
      const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
      return { top: 0, bottom: place < 0 ? 80 : (place + 1) * 40, height: 40 } as DOMRect;
    });
    show({
      'GET /meals/groceries': () =>
        mealGroceryList(
          Array.from({ length: 40 }, (_, n) =>
            mealGroceryItem({ id: n + 1, name: `Item ${n + 1}` }),
          ),
        ),
    });
    const more = await screen.findByRole('button', { name: /^show all 40 groceries$/i });
    expect(screen.queryByText('Item 40')).not.toBeInTheDocument();
    await userEvent.click(more);
    const all = await screen.findByRole('dialog', { name: 'Groceries' });
    expect(within(all).getByText('Item 40')).toBeInTheDocument();
  });
});
