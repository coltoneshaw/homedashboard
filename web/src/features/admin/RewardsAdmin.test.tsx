import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { sampleGoals } from '@/features/goals/goalsFixtures';
import { resetGoals } from '@/features/goals/goalsStore';
import { renderUi } from '@/test/renderUi';
import { resetAdmin } from './adminStore';
import { DevicesAdmin } from './DevicesAdmin';
import { GoalsAdmin } from './GoalsAdmin';
import { RewardsAdmin } from './RewardsAdmin';

beforeEach(() => {
  resetAdmin();
  resetGoals();
});

describe('RewardsAdmin', () => {
  it('adds a reward that is in the spin wheel', async () => {
    renderUi(<RewardsAdmin />, { surface: 'admin' });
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
    renderUi(<RewardsAdmin />, { surface: 'admin' });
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

describe('DevicesAdmin', () => {
  it('adds a device and revokes one after a confirm', async () => {
    renderUi(<DevicesAdmin />, { surface: 'admin' });
    await userEvent.click(screen.getByRole('button', { name: 'Add a device' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a device' });
    await userEvent.type(
      within(dialog).getByRole('textbox', { name: 'Device name' }),
      'Hall tablet',
    );
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Kind' }), 'Phone');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('row', { name: /Hall tablet.*Phone.*Never.*Active/ })).toBeVisible();

    expect(screen.queryByRole('button', { name: 'Revoke Old tablet' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Revoke Kitchen wall' }));
    const confirm = await screen.findByRole('dialog', { name: 'Revoke Kitchen wall?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Revoke' }));
    expect(screen.getByRole('row', { name: /Kitchen wall.*Revoked/ })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Revoke Kitchen wall' })).not.toBeInTheDocument();
  });
});

function rowWith(text: string) {
  const row = screen.getAllByRole('row').find((each) => each.textContent.includes(text));
  if (!row) throw new Error(`no row with ${text}`);
  return row;
}

describe('GoalsAdmin', () => {
  it('edits, adds and removes the goals the wall shows', async () => {
    // An overarching goal takes its status from the goals under it, so edit a plain one.
    const first = sampleGoals.find((goal) => goal.progress.kind !== 'group');
    const title = first?.title ?? '';
    renderUi(<GoalsAdmin />, { surface: 'admin' });
    expect(screen.getAllByRole('row')).toHaveLength(sampleGoals.length + 1);
    await userEvent.click(within(rowWith(title)).getByRole('button', { name: `Edit ${title}` }));
    const dialog = await screen.findByRole('dialog', { name: `Edit ${title}` });
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'How it is going' }),
      'Done',
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(within(rowWith(title)).getByText('Done')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Add a goal' }));
    const adding = await screen.findByRole('dialog', { name: 'Add a goal' });
    await userEvent.type(within(adding).getByRole('textbox', { name: 'Goal' }), 'Camp out twice');
    await userEvent.click(within(adding).getByRole('button', { name: 'Save' }));
    expect(within(rowWith('Camp out twice')).getByText('Whole family')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Remove Camp out twice' }));
    const confirm = await screen.findByRole('dialog', { name: 'Remove Camp out twice?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove' }));
    expect(screen.queryByText('Camp out twice')).not.toBeInTheDocument();
  });
});
