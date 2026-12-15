import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { resetAdmin } from './adminStore';
import { ChoresAdmin } from './ChoresAdmin';
import { PeopleAdmin } from './PeopleAdmin';

describe('PeopleAdmin', () => {
  beforeEach(() => {
    resetAdmin();
  });

  it('lists everyone with their role and whether a PIN is set', () => {
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    const colton = screen.getByRole('row', { name: /Colton/ });
    expect(within(colton).getByText('Adult')).toBeVisible();
    expect(within(colton).getByText('PIN set')).toBeVisible();
    expect(within(screen.getByRole('row', { name: /Winston/ })).getByText('No PIN')).toBeVisible();
  });

  it('adds a person once the name and PIN are right', async () => {
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(screen.getByRole('button', { name: 'Add a person' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a person' });
    await userEvent.type(within(dialog).getByLabelText(/^PIN/), '12');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(within(dialog).getByText('Name is needed')).toBeVisible();
    expect(within(dialog).getByText('A PIN is four digits')).toBeVisible();

    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Name' }), 'Grandma');
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'Adult or kid' }),
      'Adult',
    );
    await userEvent.type(within(dialog).getByLabelText(/^PIN/), '34');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    const grandma = screen.getByRole('row', { name: /Grandma/ });
    expect(within(grandma).getByText('Adult')).toBeVisible();
    expect(within(grandma).getByText('PIN set')).toBeVisible();
  });

  it('edits a person and removes one after a confirm', async () => {
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(screen.getByRole('button', { name: 'Edit Philip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit Philip' });
    const name = within(dialog).getByRole('textbox', { name: 'Name' });
    await userEvent.clear(name);
    await userEvent.type(name, 'Phil');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('row', { name: /Phil / })).toBeVisible();
    expect(screen.queryByRole('row', { name: /Philip/ })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Remove Winston' }));
    const confirm = await screen.findByRole('dialog', { name: 'Remove Winston?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Keep it' }));
    expect(screen.getByRole('row', { name: /Winston/ })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Remove Winston' }));
    await userEvent.click(
      within(await screen.findByRole('dialog', { name: 'Remove Winston?' })).getByRole('button', {
        name: 'Remove',
      }),
    );
    expect(screen.queryByRole('row', { name: /Winston/ })).not.toBeInTheDocument();
  });
});

describe('ChoresAdmin', () => {
  beforeEach(() => {
    resetAdmin();
  });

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
