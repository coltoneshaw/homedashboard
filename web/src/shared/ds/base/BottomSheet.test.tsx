import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { BottomSheet } from './BottomSheet';

// The phone's sheet closes the three ways a phone's list does.
describe('a bottom sheet', () => {
  it.each([
    ['Escape', () => userEvent.keyboard('{Escape}')],
    ['the Close cross', () => userEvent.click(screen.getByRole('button', { name: 'Close' }))],
    [
      'a press outside',
      async () => {
        const overlay = document.querySelector('.mantine-Drawer-overlay');
        if (!overlay) throw new Error('no overlay');
        await userEvent.click(overlay);
      },
    ],
  ])('closes on %s', async (_how, act) => {
    const onClose = vi.fn();
    renderUi(
      <BottomSheet opened onClose={onClose} title="Add">
        Grocery item
      </BottomSheet>,
    );
    expect(await screen.findByRole('dialog', { name: 'Add' })).toBeInTheDocument();
    await act();
    expect(onClose).toHaveBeenCalledOnce();
  });
});
