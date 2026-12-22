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
});
