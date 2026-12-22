import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { mealsModule } from './module';
import { resetStock } from './stockStore';

describe('StockPage', () => {
  beforeEach(() => {
    resetStock();
  });

  it('adds something to a place and counts it up and down', async () => {
    renderModule(mealsModule, { at: '/stock' });
    await userEvent.type(screen.getByRole('textbox', { name: 'What is it' }), 'Frozen lasagna');
    await userEvent.click(screen.getByRole('radio', { name: 'Fridge' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add to stock' }));
    expect(screen.getByText('Frozen lasagna')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'One more Frozen lasagna' }));
    expect(screen.getByText('Frozen lasagna').closest('div')).not.toBeNull();
    expect(screen.getAllByText('2 left').length).toBeGreaterThan(0);
    await userEvent.click(screen.getByRole('button', { name: 'Use one Frozen lasagna' }));
    await userEvent.click(screen.getByRole('button', { name: 'Use one Frozen lasagna' }));
    expect(screen.queryByText('Frozen lasagna')).not.toBeInTheDocument();
  });

  it('says it is sample content', () => {
    renderModule(mealsModule, { at: '/stock' });
    expect(screen.getByText('This is sample content')).toBeVisible();
  });

  it('lists what is in each place', () => {
    renderModule(mealsModule, { at: '/stock' });
    expect(screen.getByText('Chili')).toBeVisible();
    expect(within(document.body).getByText('Chicken broth')).toBeVisible();
  });
});
