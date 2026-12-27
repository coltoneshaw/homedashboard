import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ChoiceDialog } from './ChoiceDialog';

const GROUPS = ['Everyday', 'Home', 'Saving', 'Holidays'];
const choicesOf = (count: number) =>
  Array.from({ length: count }, (_, index) => ({
    value: `c${index}`,
    label: `Pot ${index}`,
    group: GROUPS[index % GROUPS.length] ?? '',
  }));

function draw(count: number) {
  const onPick = vi.fn();
  const onClose = vi.fn();
  renderUi(
    <ChoiceDialog
      opened
      title="Which category?"
      choices={choicesOf(count)}
      onPick={onPick}
      onClose={onClose}
    />,
  );
  return { onPick, onClose, dialog: screen.getByRole('dialog', { name: 'Which category?' }) };
}

describe('ChoiceDialog', () => {
  it.each([
    { count: 7, hasSearch: false },
    { count: 12, hasSearch: false },
    { count: 13, hasSearch: true },
    { count: 60, hasSearch: true },
  ])('with $count choices, a search box is $hasSearch', ({ count, hasSearch }) => {
    const { dialog } = draw(count);
    expect(within(dialog).queryByRole('textbox', { name: 'Search' }) !== null).toBe(hasSearch);
    expect(within(dialog).getByRole('button', { name: 'Pot 0' })).toBeVisible();
  });

  it.each([
    { typed: 'pot 45', shown: ['Pot 45'], groups: ['Home'] },
    { typed: 'saving', shown: ['Pot 2', 'Pot 58'], groups: ['Saving'] },
  ])('narrows to "$typed" and hides the groups it empties', async ({ typed, shown, groups }) => {
    const { dialog } = draw(60);
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Search' }), typed);
    for (const label of shown)
      expect(within(dialog).getByRole('button', { name: label })).toBeVisible();
    expect(within(dialog).queryByRole('button', { name: 'Pot 1' })).toBeNull();
    expect(
      within(dialog)
        .getAllByRole('group')
        .map((group) => group.getAttribute('aria-label')),
    ).toEqual(expect.arrayContaining(groups));
    expect(within(dialog).queryByRole('group', { name: 'Everyday' })).toBeNull();
  });

  it('says No match when the search empties every group', async () => {
    const { dialog } = draw(60);
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Search' }), 'zzz');
    expect(within(dialog).getByText('No match')).toBeVisible();
  });

  it.each([7, 60])('with %i choices, a tap picks one and closes', async (count) => {
    const { dialog, onPick, onClose } = draw(count);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Pot 3' }));
    expect(onPick).toHaveBeenCalledWith('c3');
    expect(onClose).toHaveBeenCalled();
  });
});
