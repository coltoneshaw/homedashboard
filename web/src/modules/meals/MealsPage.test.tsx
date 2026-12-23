import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { mealGroceryItem, mealGroceryList } from '@/test/wireFixtures';
import { mealsModule } from './module';
import { resetStock } from './stockStore';

// The dinners and the grocery list come from the server; the freezer is still sample.
function show() {
  renderModule(mealsModule, {
    at: '/meals',
    api: {
      'GET /meals/plan': planStub({ 0: recipeDay() }),
      'GET /meals/groceries': () =>
        mealGroceryList([
          mealGroceryItem({ name: 'Milk' }),
          mealGroceryItem({ id: 2, name: 'Buns', store: 'Costco' }),
        ]),
    },
  });
}

describe('MealsPage', () => {
  beforeEach(() => {
    resetStock();
  });

  it('shows the week of dinners, the groceries by store and the freezer', async () => {
    show();
    expect(await screen.findByRole('heading', { name: 'Pasta bake' })).toBeVisible();
    expect(screen.getAllByText('Not planned yet').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Costco').length).toBeGreaterThan(0);
    expect(screen.getByText('2 to get')).toBeVisible();
    expect(screen.getByText('Meals in stock')).toBeVisible();
  });

  it('takes a meal out of the freezer', async () => {
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Use one Chicken soup' }));
    expect(screen.queryByText('Chicken soup')).not.toBeInTheDocument();
  });
});
