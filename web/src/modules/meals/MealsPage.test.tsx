import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { resetStock } from './stockStore';
import { MealsPage } from './MealsPage';

describe('MealsPage', () => {
  beforeEach(() => {
    resetStock();
  });

  it('shows the week of dinners, the groceries by store and the freezer', () => {
    renderUi(<MealsPage />, { route: '/meals' });
    expect(screen.getByRole('heading', { name: 'Mon 14 · Tonight' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(screen.getByRole('img', { name: 'Leftovers, no picture yet' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Pick a dinner' })).toBeVisible();
    expect(screen.getAllByText('Costco').length).toBeGreaterThan(0);
    expect(screen.getByText('7 to get')).toBeVisible();
    expect(screen.getByText('Meals in stock')).toBeVisible();
  });

  it('ticks a grocery off and counts it', async () => {
    renderUi(<MealsPage />, { route: '/meals' });
    await userEvent.click(screen.getByRole('checkbox', { name: /Milk/ }));
    expect(screen.getByText('6 to get')).toBeVisible();
  });

  it('takes a meal out of the freezer', async () => {
    renderUi(<MealsPage />, { route: '/meals' });
    await userEvent.click(screen.getByRole('button', { name: 'Use one Chicken soup' }));
    expect(screen.queryByText('Chicken soup')).not.toBeInTheDocument();
  });

  it('marks a dinner that still needs shopping, and opens it full screen', async () => {
    renderUi(<MealsPage />, { route: '/meals' });
    expect(screen.getByText('1 to buy for Chicken fajitas')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Open Chicken fajitas' }));
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(within(sheet).getByText('1 to buy before you can cook this')).toBeVisible();
    expect(within(sheet).getByText('Start the rice.')).toBeVisible();
    await userEvent.click(within(sheet).getByRole('checkbox', { name: /Bell peppers/ }));
    expect(within(sheet).getByText('Ready to cook')).toBeVisible();
  });

  it('puts an ingredient on the grocery list when it turns out we are out of it', async () => {
    renderUi(<MealsPage />, { route: '/meals' });
    expect(screen.getByText('7 to get')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Open Pasta bake' }));
    const sheet = await screen.findByRole('dialog');
    await userEvent.click(within(sheet).getByRole('checkbox', { name: /Penne/ }));
    expect(within(sheet).getByText('2 to buy before you can cook this')).toBeVisible();
    await userEvent.click(within(sheet).getByRole('button', { name: 'Close' }));
    expect(screen.getByText('8 to get')).toBeVisible();
    expect(screen.getByText('2 to buy for Pasta bake')).toBeInTheDocument();
  });

  it('adds a meal we have and plans a day with it', async () => {
    renderUi(<MealsPage />, { route: '/meals' });
    await userEvent.type(screen.getByRole('textbox', { name: 'A meal we have' }), 'Frozen pizza');
    await userEvent.click(screen.getByRole('button', { name: 'Add' }));
    expect(screen.getByRole('button', { name: 'Use one Frozen pizza' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Pick a dinner' }));
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Sun 20' });
    await userEvent.click(within(picker).getByRole('button', { name: /Frozen pizza/ }));
    expect(screen.getByRole('heading', { name: 'Frozen pizza' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Use one Frozen pizza' })).not.toBeInTheDocument();
  });

  it('takes a stock meal off the plan and puts it back', async () => {
    renderUi(<MealsPage />, { route: '/meals' });
    await userEvent.click(screen.getByRole('button', { name: 'Pick a dinner' }));
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Sun 20' });
    await userEvent.click(within(picker).getByRole('button', { name: /Chicken soup/ }));
    expect(screen.queryByRole('button', { name: 'Use one Chicken soup' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Change' }));
    const again = await screen.findByRole('dialog', { name: 'Pick a dinner for Sun 20' });
    await userEvent.click(within(again).getByRole('button', { name: 'Take it off the plan' }));
    expect(screen.getByRole('button', { name: 'Pick a dinner' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Use one Chicken soup' })).toBeVisible();
  });
});
