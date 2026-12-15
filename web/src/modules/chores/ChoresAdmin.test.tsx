import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ChoresAdmin } from './ChoresAdmin';

describe('ChoresAdmin', () => {
  it('adds a monthly job for one person with its stars', async () => {
    renderUi(<ChoresAdmin />, { surface: 'admin' });
    expect(screen.getByRole('row', { name: /Feed the dogs.*Philip.*Weekly.*1/ })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Add a job' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a job' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Job' }), 'Wash the car');
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Who' }), 'Haley');
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'How often' }),
      'Monthly',
    );
    const stars = within(dialog).getByRole('textbox', { name: 'Stars' });
    await userEvent.clear(stars);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(within(dialog).getByText('A whole number from 1 to 5')).toBeVisible();
    await userEvent.type(stars, '3');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('row', { name: /Wash the car.*Haley.*Monthly.*3/ })).toBeVisible();
  });

  it('edits and removes a job', async () => {
    renderUi(<ChoresAdmin />, { surface: 'admin' });
    await userEvent.click(screen.getByRole('button', { name: 'Edit Set the table' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit Set the table' });
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Who' }), 'Philip');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('row', { name: /Set the table.*Philip/ })).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Remove Set the table' }));
    const confirm = await screen.findByRole('dialog', { name: 'Remove Set the table?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove' }));
    expect(screen.queryByRole('row', { name: /Set the table/ })).not.toBeInTheDocument();
  });
});
