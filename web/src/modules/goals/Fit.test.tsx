import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Fit } from './Fit';

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

/*
jsdom has no layout: the box is `room` tall and each level draws `level * 10`
of content. A resize is handed to the box's observer by hand. With `canGrow`
the box's holder grows to whatever height the box asks for, as a tile on a
phone does.
*/
function layout(canGrow = false) {
  const state = {
    room: 100,
    resize: () => {
      // Replaced by the observer when the box is drawn.
    },
  };
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(() => state.room);
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(100);
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    const drawn = this.querySelector('[data-level]');
    return drawn instanceof HTMLElement ? Number(drawn.dataset['level']) * 10 : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const asked = Number(
      this.querySelector<HTMLElement>('[style*="min-height"]')?.style.minHeight.replace('px', ''),
    );
    const height = canGrow && asked > 0 ? Math.max(state.room, asked) : state.room;
    return { top: 0, bottom: height, height } as DOMRect;
  });
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe = vi.fn();
      disconnect = vi.fn();
      constructor(callback: () => void) {
        state.resize = callback;
      }
    },
  );
  return state;
}

describe('Fit', () => {
  it.each([
    { room: 100, level: 5 },
    { room: 30, level: 3 },
    // One pixel over is rounding, not a cut line.
    { room: 29, level: 3 },
    { room: 28, level: 2 },
    { room: 0, level: 0 },
  ])('in $room starts at the most and settles on level $level', ({ room, level }) => {
    const state = layout();
    state.room = room;
    renderUi(<Fit max={5}>{(at) => <p data-level={at}>{`Level ${String(at)}`}</p>}</Fit>);
    expect(screen.getByText(`Level ${String(level)}`)).toBeVisible();
    expect(
      screen.getByText(`Level ${String(level)}`).parentElement?.dataset['grows'],
    ).toBeUndefined();
  });

  it('shows the most where the tile grows, and marks its box so the tile can', () => {
    const state = layout(true);
    state.room = 0;
    renderUi(<Fit max={5}>{(at) => <p data-level={at}>{`Level ${String(at)}`}</p>}</Fit>);
    expect(screen.getByText('Level 5')).toBeVisible();
    expect(screen.getByText('Level 5').parentElement?.dataset['grows']).toBe('');
  });

  it('checks again when the box gets smaller while it shows the most', () => {
    const state = layout();
    renderUi(<Fit max={5}>{(at) => <p data-level={at}>{`Level ${String(at)}`}</p>}</Fit>);
    expect(screen.getByText('Level 5')).toBeVisible();
    state.room = 20;
    act(() => {
      state.resize();
    });
    expect(screen.getByText('Level 2')).toBeVisible();
  });
});
