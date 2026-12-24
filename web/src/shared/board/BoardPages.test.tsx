import { act, fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useRef } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { BoardPages } from './BoardPages';
import { setIdle } from './idle/idleState';

// jsdom lays nothing out. The room shows 600px from the top of the screen;
// each page line says where it starts on the board, and the room's scroll
// moves them all up.
const view = { scrolled: 0 };

function rect(top: number, height = 0): DOMRect {
  return {
    top,
    bottom: top + height,
    left: 0,
    right: 100,
    width: 100,
    height,
    x: 0,
    y: top,
    toJSON: () => ({}),
  };
}

beforeEach(() => {
  view.scrolled = 0;
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    if (this.dataset['room'] !== undefined) return rect(0, 600);
    const at = this.dataset['at'];
    return rect(
      at === undefined ? 0 : Number(at) - view.scrolled,
      Number(this.dataset['tall'] ?? 0),
    );
  });
});

afterEach(() => {
  vi.restoreAllMocks();
});

/**
A room whose pages start at `starts` (in pixels), with its dots, and tiles
(`top` and `tall` in pixels on the board).
*/
function Board({
  starts,
  tiles = [],
}: {
  starts: readonly number[];
  tiles?: readonly { name: string; top: number; tall: number }[];
}) {
  const room = useRef<HTMLDivElement>(null);
  return (
    <>
      <div
        ref={(element) => {
          room.current = element;
          if (!element) return;
          Object.defineProperty(element, 'scrollTop', {
            configurable: true,
            get: () => view.scrolled,
          });
          element.scrollTo = (options?: ScrollToOptions | number) => {
            view.scrolled = typeof options === 'object' ? (options.top ?? 0) : 0;
            element.dispatchEvent(new Event('scroll'));
          };
        }}
        data-room=""
        data-testid="room"
      >
        {starts.map((start) => (
          <div key={start} data-rest="" data-at={start} />
        ))}
        <div data-fill="">
          {tiles.map(({ name, top, tall }) => (
            <div key={name} data-sized="" data-at={top} data-tall={tall}>
              {name}
            </div>
          ))}
        </div>
      </div>
      <BoardPages room={room} count={starts.length} />
    </>
  );
}

const current = () =>
  screen.getAllByRole('button').find((dot) => dot.getAttribute('aria-current') === 'page');

describe('BoardPages', () => {
  it.each([
    { pages: [0, 600], names: ['Page 1 of 2', 'Page 2 of 2'] },
    { pages: [0, 600, 1200], names: ['Page 1 of 3', 'Page 2 of 3', 'Page 3 of 3'] },
  ])('draws a dot a page, named, page 1 marked: $names', ({ pages, names }) => {
    renderUi(<Board starts={pages} />);
    expect(screen.getAllByRole('button').map((dot) => dot.getAttribute('aria-label'))).toEqual(
      names,
    );
    expect(current()).toHaveAccessibleName(names[0]);
  });

  it('goes to a page from its dot, and the page comes to rest at the top', async () => {
    renderUi(<Board starts={[0, 600, 1200]} />);
    await userEvent.click(screen.getByRole('button', { name: 'Page 3 of 3' }));
    expect(view.scrolled).toBe(1200);
    expect(current()).toHaveAccessibleName('Page 3 of 3');
  });

  it.each([
    { keys: '{PageDown}', page: 'Page 2 of 3', scrolled: 600 },
    { keys: '{ArrowDown}{ArrowDown}', page: 'Page 3 of 3', scrolled: 1200 },
    { keys: '{ArrowDown}{ArrowDown}{ArrowDown}', page: 'Page 3 of 3', scrolled: 1200 },
    { keys: '{PageDown}{PageUp}', page: 'Page 1 of 3', scrolled: 0 },
  ])('moves a page at a time from the keyboard: $keys', async ({ keys, page, scrolled }) => {
    renderUi(<Board starts={[0, 600, 1200]} />);
    await userEvent.tab();
    expect(screen.getByRole('button', { name: 'Page 1 of 3' })).toHaveFocus();
    await userEvent.keyboard(keys);
    expect(view.scrolled).toBe(scrolled);
    expect(current()).toHaveAccessibleName(page);
  });

  it('moves one page for one turn of the wheel, and lets the rest of the turn go', () => {
    vi.useFakeTimers({ toFake: ['performance'] });
    renderUi(<Board starts={[0, 600, 1200]} />);
    const room = screen.getByTestId('room');
    fireEvent.wheel(room, { deltaY: 40 });
    vi.advanceTimersByTime(100);
    fireEvent.wheel(room, { deltaY: 40 });
    expect(view.scrolled).toBe(600);
    vi.advanceTimersByTime(1000);
    fireEvent.wheel(room, { deltaY: -40 });
    expect(view.scrolled).toBe(0);
    vi.useRealTimers();
  });

  it('goes back to page 1 when the wall goes idle', async () => {
    renderUi(<Board starts={[0, 600]} />);
    await userEvent.click(screen.getByRole('button', { name: 'Page 2 of 2' }));
    expect(view.scrolled).toBe(600);
    act(() => {
      setIdle(true);
    });
    expect(view.scrolled).toBe(0);
    act(() => {
      setIdle(false);
    });
  });

  // Rex is cut by the foot of page 1, so page 1 leaves it out; page 2 starts with it.
  it.each([
    { page: 'Page 1 of 2', off: ['Rex'] },
    { page: 'Page 2 of 2', off: ['Clock'] },
  ])('draws only the whole tiles of $page', async ({ page, off }) => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    renderUi(
      <Board
        starts={[0, 300]}
        tiles={[
          { name: 'Clock', top: 0, tall: 290 },
          { name: 'Rex', top: 300, tall: 590 },
        ]}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: page }));
    act(() => {
      vi.advanceTimersByTime(200);
    });
    const hidden = ['Clock', 'Rex'].filter(
      (name) => screen.getByText(name).dataset['off'] !== undefined,
    );
    expect(hidden).toEqual(off);
    vi.useRealTimers();
  });
});
