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

const field = (dialog: HTMLElement) =>
  within(dialog).queryByRole('combobox', { name: 'Which category?' });

describe('ChoiceDialog', () => {
  it.each([
    { count: 7, isField: false },
    { count: 12, isField: false },
    { count: 13, isField: true },
    { count: 60, isField: true },
  ])('with $count choices, one search field is $isField', ({ count, isField }) => {
    const { dialog } = draw(count);
    expect(field(dialog) !== null).toBe(isField);
    expect(within(dialog).queryByRole('button', { name: 'Pot 0' }) === null).toBe(isField);
  });

  it("lists the choices under the server's groups when the field is tapped", async () => {
    const { dialog } = draw(60);
    await userEvent.click(field(dialog) ?? dialog);
    const list = await screen.findByRole('listbox');
    expect(within(list).getByText('Everyday')).toBeVisible();
    expect(within(list).getByText('Holidays')).toBeVisible();
    expect(within(list).getAllByRole('option')).toHaveLength(60);
  });

  it.each([
    { typed: 'pot 45', shown: ['Pot 45'], groups: ['Home'] },
    {
      typed: 'pot 5',
      shown: ['Pot 5', 'Pot 50', 'Pot 59'],
      groups: ['Home', 'Saving', 'Holidays'],
    },
  ])('narrows to "$typed" under its groups', async ({ typed, shown, groups }) => {
    const { dialog } = draw(60);
    await userEvent.type(field(dialog) ?? dialog, typed);
    const list = await screen.findByRole('listbox');
    const options = within(list)
      .getAllByRole('option')
      .map((option) => option.textContent);
    expect(options).toEqual(expect.arrayContaining(shown));
    expect(options).not.toContain('Pot 1');
    for (const group of groups) expect(within(list).getByText(group)).toBeVisible();
  });

  it('says No match when nothing is left', async () => {
    const { dialog } = draw(60);
    await userEvent.type(field(dialog) ?? dialog, 'zzz');
    expect(await screen.findByText('No match')).toBeVisible();
  });

  it('with 7 choices, a tap picks one and closes', async () => {
    const { dialog, onPick, onClose } = draw(7);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Pot 3' }));
    expect(onPick).toHaveBeenCalledWith('c3');
    expect(onClose).toHaveBeenCalled();
  });

  it('with 60 choices, picking from the list picks one and closes', async () => {
    const { dialog, onPick, onClose } = draw(60);
    await userEvent.type(field(dialog) ?? dialog, 'pot 33');
    await userEvent.click(await screen.findByRole('option', { name: 'Pot 33' }));
    expect(onPick).toHaveBeenCalledWith('c33');
    expect(onClose).toHaveBeenCalled();
  });

  it('with 60 choices, the keys pick: type, arrow down, Enter', async () => {
    const { dialog, onPick, onClose } = draw(60);
    await userEvent.type(field(dialog) ?? dialog, 'pot 3');
    await userEvent.keyboard('{ArrowDown}{Enter}');
    expect(onPick).toHaveBeenCalledWith(expect.stringMatching(/^c3/));
    expect(onClose).toHaveBeenCalled();
  });

  it('with 60 choices, Escape closes the list before the dialog', async () => {
    const { dialog, onClose } = draw(60);
    await userEvent.click(field(dialog) ?? dialog);
    expect(await screen.findByRole('listbox')).toBeInTheDocument();
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalled();
  });
});
