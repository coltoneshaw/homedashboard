import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { mealsModule } from './module';
import { resetStock } from './stockStore';

// What is still sample here is the grocery list and the freezer; the dinners come from the server.
function show() {
  renderModule(mealsModule, {
    at: '/meals',
    api: { 'GET /meals/plan': planStub({ 0: recipeDay() }) },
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
    expect(screen.getByText('7 to get')).toBeVisible();
    expect(screen.getByText('Meals in stock')).toBeVisible();
  });

  it('ticks a grocery off and counts it', async () => {
    show();
    await userEvent.click(await screen.findByRole('checkbox', { name: /Milk/ }));
    expect(screen.getByText('6 to get')).toBeVisible();
  });

  it('takes a meal out of the freezer', async () => {
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Use one Chicken soup' }));
    expect(screen.queryByText('Chicken soup')).not.toBeInTheDocument();
  });
});
