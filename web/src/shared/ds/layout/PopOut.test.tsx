import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { PopOut } from './PopOut';

describe('PopOut', () => {
  it('has a plain title and closes', async () => {
    const onClose = vi.fn();
    renderUi(
      <PopOut isOpen onClose={onClose} title="Up for grabs">
        <p>Sweep the porch</p>
      </PopOut>,
    );
    expect(await screen.findByRole('dialog', { name: 'Up for grabs' })).toBeInTheDocument();
    expect(screen.getByText('Sweep the porch')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Close' }));
    expect(onClose).toHaveBeenCalled();
  });

  it.each([
    {
      left: 2,
      total: 5,
      stars: 4,
      says: ['2 of 5 left today', '4 ★ this week'],
      bar: '3 of 5 done today',
    },
    { left: 0, total: 3, stars: undefined, says: ['All done today'], bar: '3 of 3 done today' },
    { left: 0, total: 0, stars: undefined, says: ['Nothing today'], bar: undefined },
  ])('heads a person’s list: $says', async ({ left, total, stars, says, bar }) => {
    renderUi(
      <PopOut
        isOpen
        onClose={vi.fn()}
        title="Fi's day"
        person={{ name: 'Fi', color: '#7b5cd6', left, total, stars }}
      >
        <p>row</p>
      </PopOut>,
    );
    const dialog = await screen.findByRole('dialog', { name: /Fi's day/ });
    // The head is filled with the person's own color, a hex as the server sends it.
    expect(dialog.querySelector('header')).toHaveStyle({ background: '#7b5cd6' });
    for (const text of says) expect(screen.getByText(text)).toBeInTheDocument();
    if (bar === undefined) expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
    else expect(screen.getByRole('progressbar', { name: bar })).toBeInTheDocument();
  });
});
