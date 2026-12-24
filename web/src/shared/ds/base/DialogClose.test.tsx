import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Dialog } from './Dialog';

// The X in a dialog's corner is named, and carries the touch-size rule.
describe('a dialog close button', () => {
  it.each(['wall', 'admin'] as const)(
    'is named Close on the %s surface and closes',
    async (surface) => {
      const onClose = vi.fn();
      renderUi(
        <Dialog opened onClose={onClose} title="Parent PIN">
          Enter it
        </Dialog>,
        { surface },
      );
      const close = screen.getByRole('button', { name: 'Close' });
      expect(close.className).toContain('modalClose');
      await userEvent.click(close);
      expect(onClose).toHaveBeenCalledOnce();
    },
  );
});
