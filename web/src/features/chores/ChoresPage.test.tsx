import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ChoresPage } from './ChoresPage';

describe('ChoresPage', () => {
  it('shows each person with this week and this month, and the star bank', () => {
    renderUi(<ChoresPage />, { route: '/chores' });
    expect(screen.getByRole('heading', { name: 'Chores · this week' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Winston' })).toBeVisible();
    expect(screen.getAllByText('This month').length).toBe(4);
    expect(screen.getByText('Family stars')).toBeVisible();
    expect(screen.getByText('4 more for a spin of the wheel')).toBeVisible();
  });

  it('adds stars to the bank when a job is ticked', async () => {
    renderUi(<ChoresPage />, { route: '/chores' });
    await userEvent.click(screen.getByRole('checkbox', { name: /Shovel the walk/ }));
    expect(screen.getByText('2 more for a spin of the wheel')).toBeVisible();
  });

  it('credits an up-for-grabs job to whoever did it, then spends stars', async () => {
    renderUi(<ChoresPage />, { route: '/chores' });
    await userEvent.click(screen.getByRole('checkbox', { name: /Take out the bins/ }));
    const dialog = await screen.findByRole('dialog', { name: 'Who did it?' });
    await userEvent.click(within(dialog).getByRole('button', { name: /Philip/ }));
    expect(screen.getByText('Philip did it')).toBeVisible();
    expect(screen.getByText('2 more for a spin of the wheel')).toBeVisible();
    await userEvent.click(screen.getAllByRole('button', { name: 'Get it' })[0] ?? document.body);
    expect(screen.getByText('8 more for a spin of the wheel')).toBeVisible();
  });
});
