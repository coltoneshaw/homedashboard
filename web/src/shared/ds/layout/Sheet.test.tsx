import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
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
});
