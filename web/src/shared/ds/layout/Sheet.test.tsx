import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { Sheet } from './Sheet';

describe('Sheet', () => {
  it('names the dialog and has one heading, its title, not a heading inside a heading', () => {
    renderUi(
      <Sheet isOpen onClose={() => undefined} title="Dinners this week" aside="December">
        <p>Body</p>
      </Sheet>,
    );
    const dialog = screen.getByRole('dialog', { name: /Dinners this week/ });
    const headings = within(dialog).getAllByRole('heading');
    expect(headings).toHaveLength(1);
    expect(headings[0]).toHaveTextContent('Dinners this week');
    expect(headings[0]?.parentElement?.closest('h1, h2, h3, h4, h5, h6')).toBeNull();
  });

  it('keeps a long title and the header buttons apart, so the buttons can go under it', () => {
    const title = 'Saturday long run with hill repeats and a cool down';
    renderUi(
      <Sheet
        isOpen
        onClose={() => undefined}
        title={title}
        actions={
          <>
            <Button>Edit</Button>
            <Button>Remove</Button>
          </>
        }
      >
        <p>Body</p>
      </Sheet>,
    );
    const dialog = screen.getByRole('dialog', { name: title });
    const heading = within(dialog).getByRole('heading', { name: title });
    // The title and the buttons are two items of the header row: on a phone the
    // row wraps between them rather than squeezing the title beside them.
    const row = heading.closest('header');
    expect(row).not.toBeNull();
    const buttons = ['Edit', 'Remove', 'Close'].map((name) =>
      within(dialog).getByRole('button', { name }),
    );
    for (const button of buttons) {
      expect(button.closest('header')).toBe(row);
      expect(heading.parentElement?.contains(button)).toBe(false);
    }
  });
});
