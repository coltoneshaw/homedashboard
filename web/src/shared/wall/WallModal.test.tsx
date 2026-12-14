import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WallModal } from './WallModal';

describe('WallModal', () => {
  it('is a dialog named by its title, inside the wall', () => {
    const { container } = renderUi(
      <WallModal opened onClose={vi.fn()} title="Send to a phone">
        <p>Scan this with a phone camera.</p>
      </WallModal>,
    );
    const dialog = screen.getByRole('dialog', { name: 'Send to a phone' });
    expect(dialog).toHaveTextContent('Scan this with a phone camera.');
    // Inside the wall root, so it keeps the tokens and scales with the canvas.
    expect(container.querySelector('[data-wall]')).toContainElement(dialog);
  });

  it('shows nothing while closed', () => {
    renderUi(
      <WallModal opened={false} onClose={vi.fn()} title="Send to a phone">
        <p>Scan this with a phone camera.</p>
      </WallModal>,
    );
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('asks to close from its close button', async () => {
    const onClose = vi.fn();
    renderUi(
      <WallModal opened onClose={onClose} title="Send to a phone">
        <p>Scan this with a phone camera.</p>
      </WallModal>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Close' }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
