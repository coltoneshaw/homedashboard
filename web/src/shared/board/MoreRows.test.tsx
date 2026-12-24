import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useRef, useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { setIdle } from './idle/idleState';
import { MoreRows } from './MoreRows';

// jsdom lays nothing out. The room shows 600px; each tile says where its top
// is on the board, and the room's scroll moves them all up.
const view = { scrolled: 0 };
const ROOM = 600;

function rect(top: number, height: number): DOMRect {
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
    if (this.dataset['room'] !== undefined) return rect(0, ROOM);
    const at = this.dataset['at'];
    return at === undefined ? rect(0, 0) : rect(Number(at) - view.scrolled, 200);
  });
  vi.spyOn(HTMLElement.prototype, 'scrollIntoView').mockImplementation(function (
    this: HTMLElement,
  ) {
    view.scrolled = Number(this.dataset['at']);
    for (const room of document.querySelectorAll('[data-room]')) {
      room.dispatchEvent(new Event('scroll'));
    }
  });
});

afterEach(() => {
  vi.restoreAllMocks();
});

/**
A board of 200px rows, a tile in each at `tops`, in a room that shows three of them.
With `canAdd` a button adds a tile in a new row at its foot.
*/
function Board({ tops: first, canAdd = false }: { tops: readonly number[]; canAdd?: boolean }) {
  const room = useRef<HTMLDivElement>(null);
  const [tops, setTops] = useState(first);
  return (
    <>
      <div
        ref={(element) => {
          room.current = element;
          if (!element) {
            return;
          }

          Object.defineProperty(element, 'scrollTop', {
            configurable: true,
            get: () => view.scrolled,
          });
          element.scrollTo = () => {
            view.scrolled = 0;
            element.dispatchEvent(new Event('scroll'));
          };
        }}
        data-room=""
      >
        <div data-fill="">
          {tops.map((top) => (
            <div key={`line ${String(top)}`} data-rest="" data-at={top} />
          ))}
          {tops.map((top) => (
            <div key={top} data-sized="" data-at={top}>{`Tile at ${String(top)}`}</div>
          ))}
        </div>
      </div>
      <MoreRows room={room} />
      {canAdd ? (
        <button
          type="button"
          onClick={() => {
            setTops([...tops, tops.length * 200]);
          }}
        >
          Add a tile
        </button>
      ) : null}
    </>
  );
}

describe('MoreRows', () => {
  it.each([
    { name: 'everything shows: nothing is drawn', tops: [0, 200, 400], more: null },
    { name: 'one row below: +1 more', tops: [0, 200, 400, 600], more: '+1 more' },
    { name: 'two rows below: +2 more', tops: [0, 200, 400, 600, 800], more: '+2 more' },
  ])('$name', ({ tops, more }) => {
    renderUi(<Board tops={tops} />);
    if (more === null) {
      expect(screen.queryByRole('button')).not.toBeInTheDocument();
    } else {
      expect(screen.getByRole('button', { name: more })).toBeVisible();
    }
    expect(screen.queryByRole('button', { name: 'Back to top' })).not.toBeInTheDocument();
  });

  it('counts again when a tile is added to a board that already scrolls', async () => {
    renderUi(<Board tops={[0, 200, 400, 600]} canAdd />);
    expect(screen.getByRole('button', { name: '+1 more' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    expect(await screen.findByRole('button', { name: '+2 more' })).toBeVisible();
  });

  it('moves down to the next rows, then offers the way back', async () => {
    renderUi(<Board tops={[0, 200, 400, 600, 800]} />);
    await userEvent.click(screen.getByRole('button', { name: '+2 more' }));
    // At the next rest the last tile shows; one row is still below.
    expect(screen.getByRole('button', { name: '+1 more' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Back to top' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: '+1 more' }));
    expect(screen.queryByRole('button', { name: /more$/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Back to top' }));
    expect(screen.getByRole('button', { name: '+2 more' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Back to top' })).not.toBeInTheDocument();
  });

  it('is reached and pressed from the keyboard', async () => {
    renderUi(<Board tops={[0, 200, 400, 600]} />);
    await userEvent.tab();
    expect(screen.getByRole('button', { name: '+1 more' })).toHaveFocus();
    await userEvent.keyboard('{Enter}');
    expect(screen.getByRole('button', { name: 'Back to top' })).toBeVisible();
  });

  it('goes back to the top when the wall goes idle', async () => {
    renderUi(<Board tops={[0, 200, 400, 600]} />);
    await userEvent.click(screen.getByRole('button', { name: '+1 more' }));
    expect(view.scrolled).toBe(200);
    act(() => {
      setIdle(true);
    });
    expect(view.scrolled).toBe(0);
    act(() => {
      setIdle(false);
    });
  });
});
