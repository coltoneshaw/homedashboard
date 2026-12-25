import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { COVER_LIMIT_MS, resetIdle, setCovered, setIdle, whenCovered } from './idleState';

beforeEach(() => {
  vi.useFakeTimers();
  resetIdle();
});
afterEach(() => {
  vi.useRealTimers();
  resetIdle();
});

// A due sign-out is never later than on main and nothing takes it back: it runs at the first of
// the photos covering the screen, a touch or key, the idle ending, the caller going, the limit, and
// at once where no idle screen comes.
describe('a run that is due while the photos come', () => {
  const rows = [
    {
      what: 'no idle screen comes: one turn later, at once',
      go: () => undefined,
      at: 0,
      idle: false,
    },
    {
      what: 'the photos cover the screen',
      go: () => {
        setCovered(true);
      },
      at: 100,
      idle: true,
    },
    {
      what: 'a touch before they cover it',
      go: () => {
        document.dispatchEvent(new Event('pointerdown'));
      },
      at: 100,
      idle: true,
    },
    {
      what: 'a key before they cover it',
      go: () => {
        document.dispatchEvent(new Event('keydown'));
      },
      at: 100,
      idle: true,
    },
    {
      what: 'the screen stops being idle',
      go: () => {
        setIdle(false);
      },
      at: 100,
      idle: true,
    },
    {
      what: 'the cover never comes: the limit',
      go: () => undefined,
      at: COVER_LIMIT_MS,
      idle: true,
    },
  ] as const;

  it.each(rows)('runs once, when $what', async ({ go, at, idle }) => {
    if (idle) setIdle(true);
    const ran = vi.fn();
    whenCovered(ran);
    await vi.advanceTimersByTimeAsync(1);
    if (!idle) {
      expect(ran).toHaveBeenCalledTimes(1);
      return;
    }
    expect(ran).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(99);
    go();
    await vi.advanceTimersByTimeAsync(at === COVER_LIMIT_MS ? COVER_LIMIT_MS : 0);
    expect(ran).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(COVER_LIMIT_MS * 2);
    expect(ran).toHaveBeenCalledTimes(1);
  });

  it('runs at once when the caller goes first, and not again', async () => {
    setIdle(true);
    const ran = vi.fn();
    const flush = whenCovered(ran);
    await vi.advanceTimersByTimeAsync(1);
    flush();
    expect(ran).toHaveBeenCalledTimes(1);
    setCovered(true);
    await vi.advanceTimersByTimeAsync(COVER_LIMIT_MS * 2);
    expect(ran).toHaveBeenCalledTimes(1);
  });

  it('runs even when the caller goes before the screen has been looked at', () => {
    const ran = vi.fn();
    whenCovered(ran)();
    expect(ran).toHaveBeenCalledTimes(1);
  });
});
