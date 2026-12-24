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
  isArranging = false,
}: {
  starts: readonly number[];
  tiles?: readonly { name: string; top: number; tall: number }[];
  isArranging?: boolean;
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
        data-arranging={isArranging ? '' : undefined}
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

  it('jumps straight to a page from its dot: page 3 from page 1, resting at its top', async () => {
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

  const clockAndRex = [
    { name: 'Clock', top: 0, tall: 290 },
    { name: 'Rex', top: 300, tall: 590 },
  ];

  // Rex is cut by the foot of page 1, so page 1 leaves it out; page 2 starts with it.
  it.each([
    { page: 'Page 1 of 2', off: ['Rex'], tiles: clockAndRex },
    { page: 'Page 2 of 2', off: ['Clock'], tiles: clockAndRex },
    // Taller than the room (600px), Rex is never whole: it is drawn, not lost.
    {
      page: 'Page 1 of 2',
      off: [],
      tiles: [
        { name: 'Clock', top: 0, tall: 290 },
        { name: 'Rex', top: 300, tall: 700 },
      ],
    },
  ])('draws only the whole tiles of $page: off $off', async ({ page, off, tiles }) => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    renderUi(<Board starts={[0, 300]} tiles={tiles} />);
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

  // While arranging, every tile is drawn so a held one can be carried, the
  // wheel scrolls the board freely instead of paging, and the dots still work.
  describe('while arranging', () => {
    const tiles = [
      { name: 'Clock', top: 0, tall: 290 },
      { name: 'Rex', top: 300, tall: 590 },
    ];

    it.each([{ page: 'Page 1 of 2' }, { page: 'Page 2 of 2' }])(
      'leaves no tile off on $page',
      async ({ page }) => {
        vi.useFakeTimers({ shouldAdvanceTime: true });
        renderUi(<Board starts={[0, 300]} tiles={tiles} isArranging />);
        await userEvent.click(screen.getByRole('button', { name: page }));
        act(() => {
          vi.advanceTimersByTime(200);
        });
        expect(document.querySelectorAll('[data-off]')).toHaveLength(0);
        vi.useRealTimers();
      },
    );

    it('does not page on a turn of the wheel', () => {
      renderUi(<Board starts={[0, 300]} tiles={tiles} isArranging />);
      const isScrollLeftFree = fireEvent.wheel(screen.getByTestId('room'), { deltaY: 40 });
      expect(isScrollLeftFree).toBe(true);
      expect(view.scrolled).toBe(0);
      expect(current()).toHaveAccessibleName('Page 1 of 2');
    });

    it('goes to a page from its dot', async () => {
      renderUi(<Board starts={[0, 300]} tiles={tiles} isArranging />);
      await userEvent.click(screen.getByRole('button', { name: 'Page 2 of 2' }));
      expect(view.scrolled).toBe(300);
      expect(current()).toHaveAccessibleName('Page 2 of 2');
    });
  });

  // The rows settle after the first read (a tile grows, a row's height is
  // worked out again): Savings moves up into a hole and Spending down past the
  // page's foot. The marks follow, so the cut tile is not drawn.
  it.each([
    {
      name: 'a tall tile pushed past the foot after the first read',
      before: { Savings: 700, Spending: 300 },
      after: { Savings: 300, Spending: 400 },
      off: ['Spending'],
    },
    {
      name: 'a tile moved below the page after the first read',
      before: { Savings: 0, Spending: 300 },
      after: { Savings: 0, Spending: 1300 },
      off: ['Spending'],
    },
  ])('reads the whole tiles again when the rows settle: $name', ({ before, after, off }) => {
    // Only what watches a tile or the grid hears it: the room itself keeps its size.
    const watchers: { target: Element; fire: () => void }[] = [];
    vi.stubGlobal(
      'ResizeObserver',
      class {
        unobserve = vi.fn();
        disconnect = vi.fn();
        constructor(private readonly callback: () => void) {}
        observe(target: Element) {
          watchers.push({ target, fire: this.callback });
        }
      },
    );
    renderUi(
      <Board
        starts={[0, 300]}
        tiles={[
          { name: 'Savings', top: before.Savings, tall: 290 },
          { name: 'Spending', top: before.Spending, tall: 290 },
        ]}
      />,
    );
    for (const [name, top] of Object.entries(after)) {
      screen.getByText(name).dataset['at'] = String(top);
    }
    act(() => {
      for (const { target, fire } of watchers) {
        if (target instanceof HTMLElement && target.dataset['room'] === undefined) fire();
      }
    });
    const hidden = ['Savings', 'Spending'].filter(
      (name) => screen.getByText(name).dataset['off'] !== undefined,
    );
    expect(hidden).toEqual(off);
    vi.unstubAllGlobals();
  });

  // The first read can come before the rows are laid out, when every line is
  // at the top and the last page looks like the one showing. When the rows
  // settle the page showing is read again: page 1.
  it('reads the page showing again when the rows settle', () => {
    const watchers: { target: Element; fire: () => void }[] = [];
    vi.stubGlobal(
      'ResizeObserver',
      class {
        unobserve = vi.fn();
        disconnect = vi.fn();
        constructor(private readonly callback: () => void) {}
        observe(target: Element) {
          watchers.push({ target, fire: this.callback });
        }
      },
    );
    const { container } = renderUi(<Board starts={[0, 1, 2]} />);
    expect(current()).toHaveAccessibleName('Page 3 of 3');
    const lines = [...container.querySelectorAll<HTMLElement>('[data-rest]')];
    for (const [index, line] of lines.entries()) line.dataset['at'] = String(index * 600);
    act(() => {
      for (const { fire } of watchers) fire();
    });
    expect(current()).toHaveAccessibleName('Page 1 of 3');
    vi.unstubAllGlobals();
  });
});
