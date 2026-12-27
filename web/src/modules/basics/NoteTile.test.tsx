import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NoteTile } from './BasicTiles';

const lines = ['One', 'Two', 'Three', 'Four', 'Five', 'Six', 'Seven'];
const words = lines.join('\n');

describe('a note', () => {
  it('lists each line', () => {
    renderUi(<NoteTile settings={{ title: 'This week', words, emphasis: 'normal' }} size="2x2" />);
    const list = screen.getByRole('list', { name: 'This week' });
    for (const line of lines) {
      expect(within(list).getByText(line)).toBeInTheDocument();
    }
  });

  it('opens whole on a tap', async () => {
    const user = userEvent.setup();
    renderUi(<NoteTile settings={{ title: 'This week', words, emphasis: 'normal' }} size="1x1" />);
    await user.click(screen.getByRole('button', { name: /this week/i }));
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText('Seven')).toBeInTheDocument();
  });
});
