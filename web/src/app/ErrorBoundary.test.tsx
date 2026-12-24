import { act, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { health } from '@/test/wireFixtures';
import { refuse, stubApi } from '@/test/stubApi';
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

/**
The server, up or down as the test says, and how many times it was asked.
*/
function server(first: 'up' | 'down' | 'silent' = 'up') {
  const state = { is: first, asked: 0 };
  stubApi({
    'GET /health': () => {
      state.asked += 1;
      if (state.is === 'silent') return new Promise<never>(() => undefined);
      return state.is === 'up' ? health({ status: 'ok' }) : refuse(502, 'Bad Gateway');
    },
  });
  return state;
}

async function pass(seconds: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
  });
}
const log = 'wall.reloads';

describe('ErrorBoundary', () => {
  const reload = vi.fn();

  beforeEach(() => {
    vi.useFakeTimers();
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    vi.stubGlobal('location', { reload });
    sessionStorage.clear();
    server();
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

  it('counts down and, the server answering, loads the screen again after ten seconds', async () => {
    fault();
    expect(screen.getByText('Loading again in 10')).toBeVisible();
    await pass(3);
    expect(screen.getByText('Loading again in 7')).toBeVisible();
    await pass(6);
    expect(reload).not.toHaveBeenCalled();
    await pass(1);
    expect(reload).toHaveBeenCalledOnce();
  });

  it('asks the server before it loads again, when Try again is tapped', async () => {
    const up = server();
    fault();
    await act(async () => {
      screen.getByRole('button', { name: 'Try again' }).click();
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(up.asked).toBe(1);
    expect(reload).toHaveBeenCalledOnce();
  });

  describe('with the server away', () => {
    it('keeps the screen, says it is waiting, and spends no try', async () => {
      server('down');
      fault();
      await pass(10);
      expect(reload).not.toHaveBeenCalled();
      expect(screen.getByText('Waiting for the server')).toBeVisible();
      expect(screen.getByRole('heading', { name: 'This did not load' })).toBeVisible();
      await pass(120);
      expect(reload).not.toHaveBeenCalled();
      expect(sessionStorage.getItem(log)).toBeNull();
    });

    it('asks again every ten seconds, and loads, and spends one try, when it comes back', async () => {
      const state = server('down');
      fault();
      await pass(10);
      expect(state.asked).toBe(1);
      await pass(10);
      expect(state.asked).toBe(2);
      state.is = 'up';
      await pass(10);
      expect(reload).toHaveBeenCalledOnce();
      expect(JSON.parse(sessionStorage.getItem(log) ?? '[]')).toHaveLength(1);
    });

    it('counts a server that does not answer in five seconds as away', async () => {
      const state = server('silent');
      fault();
      await pass(10);
      expect(screen.queryByText('Waiting for the server')).toBeNull();
      await pass(5);
      expect(screen.getByText('Waiting for the server')).toBeVisible();
      expect(reload).not.toHaveBeenCalled();
      state.is = 'up';
      await pass(10);
      expect(reload).toHaveBeenCalledOnce();
    });

    it('Try again says so and stays, then loads when the server answers', async () => {
      const state = server('down');
      fault();
      await act(async () => {
        screen.getByRole('button', { name: 'Try again' }).click();
        await vi.advanceTimersByTimeAsync(0);
      });
      expect(screen.getByText('Waiting for the server')).toBeVisible();
      expect(reload).not.toHaveBeenCalled();
      state.is = 'up';
      await pass(10);
      expect(reload).toHaveBeenCalledOnce();
      expect(sessionStorage.getItem(log)).toBeNull();
    });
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
  ])('with $what, loads again by itself $reloads time(s)', async ({ log: before, reloads }) => {
    const now = Date.now();
    sessionStorage.setItem(
      log,
      JSON.stringify(Array.isArray(before) ? before.map((offset) => now + offset) : before),
    );
    fault();
    await pass(5 * 60);
    expect(reload).toHaveBeenCalledTimes(reloads);
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('shows no countdown when the three tries are spent', () => {
    const now = Date.now();
    sessionStorage.setItem(log, JSON.stringify([now - 1000, now - 2000, now - 3000]));
    fault();
    expect(screen.queryByText(/Loading again in/)).toBeNull();
  });

  it('writes down each reload it makes, so the third one is the last', async () => {
    for (let go = 0; go < 4; go += 1) {
      const view = render(
        <ErrorBoundary>
          <Broken />
        </ErrorBoundary>,
      );
      await pass(11);
      view.unmount();
    }
    expect(reload).toHaveBeenCalledTimes(3);
  });
});
