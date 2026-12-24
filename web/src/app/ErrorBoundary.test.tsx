import { act, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ErrorBoundary } from './ErrorBoundary';

function Broken(): never {
  throw new RangeError('Invalid time zone specified');
}

function fault() {
  render(
    <ErrorBoundary>
      <Broken />
    </ErrorBoundary>,
  );
}

const MINUTE = 60_000;
const log = 'wall.reloads';

describe('ErrorBoundary', () => {
  const reload = vi.fn();

  beforeEach(() => {
    vi.useFakeTimers();
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    vi.stubGlobal('location', { reload });
    sessionStorage.clear();
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    reload.mockClear();
  });

  it('shows This did not load with Try again instead of a blank page', () => {
    fault();
    expect(screen.getByRole('alert')).toBeVisible();
    expect(screen.getByRole('heading', { name: 'This did not load' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('draws its children when nothing fails', () => {
    render(
      <ErrorBoundary>
        <p>Fine</p>
      </ErrorBoundary>,
    );
    expect(screen.getByText('Fine')).toBeVisible();
  });

  it('counts down and loads the screen again by itself after ten seconds', () => {
    fault();
    expect(screen.getByText('Loading again in 10')).toBeVisible();
    act(() => {
      vi.advanceTimersByTime(3000);
    });
    expect(screen.getByText('Loading again in 7')).toBeVisible();
    act(() => {
      vi.advanceTimersByTime(6000);
    });
    expect(reload).not.toHaveBeenCalled();
    act(() => {
      vi.advanceTimersByTime(1000);
    });
    expect(reload).toHaveBeenCalledOnce();
  });

  it('loads at once when Try again is tapped', () => {
    fault();
    act(() => {
      screen.getByRole('button', { name: 'Try again' }).click();
    });
    expect(reload).toHaveBeenCalledOnce();
  });

  it.each([
    {
      what: 'two reloads in the last five minutes',
      log: [-1, -2].map((m) => m * MINUTE),
      reloads: 1,
    },
    {
      what: 'three reloads in the last five minutes',
      log: [-1, -2, -3].map((m) => m * MINUTE),
      reloads: 0,
    },
    {
      what: 'three reloads, two of them over five minutes ago',
      log: [-1, -6, -7].map((m) => m * MINUTE),
      reloads: 1,
    },
    { what: 'a log that is not a list', log: 'broken', reloads: 1 },
  ])('with $what, loads again by itself $reloads time(s)', ({ log: before, reloads }) => {
    const now = Date.now();
    sessionStorage.setItem(
      log,
      JSON.stringify(Array.isArray(before) ? before.map((offset) => now + offset) : before),
    );
    fault();
    act(() => {
      vi.advanceTimersByTime(5 * MINUTE);
    });
    expect(reload).toHaveBeenCalledTimes(reloads);
    expect(screen.queryByText(/Loading again in/) === null).toBe(reloads === 0);
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('writes down each reload it makes, so the third one is the last', () => {
    for (let go = 0; go < 4; go += 1) {
      const view = render(
        <ErrorBoundary>
          <Broken />
        </ErrorBoundary>,
      );
      act(() => {
        vi.advanceTimersByTime(11_000);
      });
      view.unmount();
    }
    expect(reload).toHaveBeenCalledTimes(3);
  });
});
