import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Tile } from './Tile';

afterEach(() => {
  vi.restoreAllMocks();
});

describe('a tile title', () => {
  // The title's words are `words` wide in a box `room` wide.
  it.each([
    { words: 100, room: 300, hint: true },
    { words: 100, room: 100, hint: true },
    { words: 135, room: 133, hint: false },
    { words: 300, room: 120, hint: false },
  ])('with $words of words in $room keeps the hint: $hint', ({ words, room, hint }) => {
    vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockReturnValue(words);
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(room);
    renderUi(
      <Tile label="Up for grabs" hint="Anyone">
        <p>Inside</p>
      </Tile>,
    );
    expect(screen.getByText('Up for grabs')).toBeVisible();
    if (hint) expect(screen.getByText('Anyone')).toBeVisible();
    else expect(screen.queryByText('Anyone')).toBeNull();
  });

  // In a narrow tile the controls go under the title, which then has the row:
  // the hint goes all the same rather than show cut to a letter.
  it.each([
    { controlsTop: 0, hint: true },
    { controlsTop: 30, hint: false },
  ])('with the controls $controlsTop px down keeps the hint: $hint', ({ controlsTop, hint }) => {
    vi.spyOn(HTMLElement.prototype, 'offsetTop', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.textContent === 'Up for grabs' ? 0 : controlsTop;
    });
    vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(20);
    renderUi(
      <Tile label="Up for grabs" hint="Anyone" onOpen={() => undefined}>
        <p>Inside</p>
      </Tile>,
    );
    expect(screen.getByRole('button', { name: 'Open Up for grabs full screen' })).toBeVisible();
    if (hint) expect(screen.getByText('Anyone')).toBeVisible();
    else expect(screen.queryByText('Anyone')).toBeNull();
  });

  it('wraps to a second line between words, never inside one', () => {
    renderUi(
      <Tile label="Dinners this week">
        <p>Inside</p>
      </Tile>,
    );
    const title = screen.getByText('Dinners this week');
    expect(title).toHaveAttribute('data-line-clamp');
    expect(title).not.toHaveAttribute('data-truncate');
    expect(getComputedStyle(title).minWidth).toBe('min-content');
  });
});
