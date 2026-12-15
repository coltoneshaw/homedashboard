import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { GoalsAdmin } from './GoalsAdmin';
import { sampleGoals } from './goalsFixtures';
import { resetGoals } from './goalsStore';

beforeEach(() => {
  resetGoals();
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
