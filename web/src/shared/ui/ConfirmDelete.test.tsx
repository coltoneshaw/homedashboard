import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ConfirmDelete } from './ConfirmDelete';

function renderDelete(onConfirm: () => void) {
  renderUi(
    <ConfirmDelete
      title="Delete Pillow fort?"
      message="It leaves the reward shop. Stars already spent on it stay spent."
      onConfirm={onConfirm}
    />,
    { theme: 'admin' },
  );
}

describe('ConfirmDelete', () => {
  it('asks before deleting anything', async () => {
    const onConfirm = vi.fn();
    renderDelete(onConfirm);
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }));

    const dialog = await screen.findByRole('dialog', { name: 'Delete Pillow fort?' });
    expect(dialog).toHaveTextContent('Stars already spent on it stay spent.');
    expect(onConfirm).not.toHaveBeenCalled();
  });

  it('deletes once confirmed', async () => {
    const onConfirm = vi.fn();
    renderDelete(onConfirm);
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }));
    const dialog = await screen.findByRole('dialog');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Delete' }));

    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('keeps it when asked to', async () => {
    const onConfirm = vi.fn();
    renderDelete(onConfirm);
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }));
    const dialog = await screen.findByRole('dialog');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Keep it' }));

    expect(onConfirm).not.toHaveBeenCalled();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('can be worded for what it does', () => {
    renderUi(
      <ConfirmDelete
        label="Revoke"
        title="Revoke Kitchen tablet?"
        message="It signs out."
        onConfirm={vi.fn()}
      />,
      { theme: 'admin' },
    );
    expect(screen.getByRole('button', { name: 'Revoke' })).toBeInTheDocument();
  });
});
