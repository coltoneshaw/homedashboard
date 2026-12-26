import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { flushMeasures } from './measureQueue';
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

  // Two lines beside the controls are fine; a label that needs three gets the
  // row to itself and the controls go under it. Never cut inside a word.
  it.each([
    { lines: 2, flex: '1 1 0px' },
    { lines: 3, flex: '1 1 100%' },
  ])('needing $lines lines beside the controls takes flex $flex', async ({ lines, flex }) => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(300);
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(100);
    // A line of words is 20 tall: the one-letter copy is one line.
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.textContent === 'M' ? 20 : lines * 20;
    });
    renderUi(
      <Tile label="Dinners this week" onOpen={() => undefined}>
        <p>Inside</p>
      </Tile>,
    );
    // The labels of a page are measured together, just after it is drawn.
    await act(() => Promise.resolve());
    const title = screen.getByText('Dinners this week');
    expect(title.style.flex).toBe(flex);
    expect(title).toHaveAttribute('data-line-clamp');
    expect(title).not.toHaveAttribute('data-truncate');
    expect(getComputedStyle(title).minWidth).toBe('min-content');
    expect(
      screen.getByRole('button', { name: 'Open Dinners this week full screen' }),
    ).toBeVisible();
  });

  // On a board a row is room a list needs: the controls stay beside the label,
  // which shows the whole words that fit and an ellipsis, never a word cut, and
  // keeps its whole words as its name and on hover.
  it.each([
    { lines: 2, clamped: false },
    { lines: 3, clamped: true },
  ])('on a board, needing $lines lines, is clamped: $clamped', async ({ lines, clamped }) => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(300);
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(100);
    // The whole label needs `lines`; with an ellipsis, 'Dinners this…' needs
    // the same and 'Dinners…' one line.
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.textContent === 'M' || this.textContent === 'Dinners…' ? 20 : lines * 20;
    });
    renderUi(
      <div data-board="">
        <Tile label="Dinners this week" onOpen={() => undefined}>
          <p>Inside</p>
        </Tile>
      </div>,
    );
    // The labels of a page are measured together, just after it is drawn.
    await act(() => Promise.resolve());
    const title = screen.getByRole('heading', { name: 'Dinners this week' });
    expect(title.style.flex).toBe('1 1 0px');
    expect(title.dataset['clamped'] !== undefined).toBe(clamped);
    expect(title).toHaveTextContent(clamped ? 'Dinners…' : 'Dinners this week');
    if (clamped) expect(title).toHaveAttribute('title', 'Dinners this week');
    else expect(title).not.toHaveAttribute('title');
    expect(
      screen.getByRole('button', { name: 'Open Dinners this week full screen' }),
    ).toBeVisible();
  });

  // A light family tile keeps its dot, and the label fits the same two lines
  // beside the controls: the dot is the label's padding, not one of its words.
  it('a light family tile on a board keeps its dot and its clamped label', async () => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(300);
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(100);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.textContent === 'M' || this.textContent === 'Dinners…' ? 20 : 60;
    });
    renderUi(
      <div data-board="">
        <Tile label="Dinners this week" hasFamilyDot onOpen={() => undefined}>
          <p>Inside</p>
        </Tile>
      </div>,
    );
    // The labels of a page are measured together, just after it is drawn.
    await act(() => Promise.resolve());
    const title = screen.getByRole('heading', { name: 'Dinners this week' });
    expect(title).toHaveAttribute('data-dot');
    expect(title).toHaveAttribute('data-clamped');
    expect(title).toHaveTextContent('Dinners…');
    expect(title.querySelector('span')).toBeNull();
    expect(
      screen.getByRole('button', { name: 'Open Dinners this week full screen' }),
    ).toBeVisible();
  });
});

describe('a tile taken away while its title is measured', () => {
  it('leaves nothing behind and does not throw when the later steps run', () => {
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(40);
    const { unmount } = renderUi(
      <Tile label="Up for grabs" hint="Anyone">
        <p>Inside</p>
      </Tile>,
    );
    act(() => {
      flushMeasures();
    });
    unmount();
    expect(() => {
      flushMeasures();
    }).not.toThrow();
    expect(document.body.textContent).toBe('');
  });
});
