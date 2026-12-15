import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderAdmin } from '@/test/renderUi';
import { choresModule } from './module';

describe('RewardsAdmin', () => {
  it('adds a reward that is in the spin wheel', async () => {
    renderAdmin(choresModule, 'rewards');
    const movie = screen.getByRole('row', { name: /Pick the movie/ });
    expect(within(movie).getByText('On the wheel')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Add a reward' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a reward' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(within(dialog).getByText('Reward is needed')).toBeVisible();
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Reward' }), 'Zoo day');
    const cost = within(dialog).getByRole('textbox', { name: 'Stars it costs' });
    await userEvent.clear(cost);
    await userEvent.type(cost, '20');
    await userEvent.click(within(dialog).getByRole('switch', { name: /In the spin wheel/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('row', { name: /Zoo day.*20.*On the wheel/ })).toBeVisible();
  });

  it('takes a reward off the wheel, and removes one', async () => {
    renderAdmin(choresModule, 'rewards');
    await userEvent.click(screen.getByRole('button', { name: 'Edit Pick the movie' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit Pick the movie' });
    await userEvent.click(within(dialog).getByRole('switch', { name: /In the spin wheel/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('row', { name: /Pick the movie.*Not on the wheel/ })).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Remove Ice cream trip' }));
    const confirm = await screen.findByRole('dialog', { name: 'Remove Ice cream trip?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove' }));
    expect(screen.queryByRole('row', { name: /Ice cream trip/ })).not.toBeInTheDocument();
  });
});
