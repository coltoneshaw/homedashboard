import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { useNow } from './useNow';

function Clock({ intervalMs }: { intervalMs?: number }) {
  const now = useNow(intervalMs);
  return <p>{now.toISOString()}</p>;
}

afterEach(() => {
  vi.useRealTimers();
});

describe('useNow', () => {
  it("stays on the server's time when the server's clock is fixed", () => {
    vi.useFakeTimers();
    renderUi(<Clock />);
    expect(screen.getByText('2026-12-14T16:05:00.000Z')).toBeInTheDocument();

    act(() => {
      vi.advanceTimersByTime(5 * 60_000);
    });
    expect(screen.getByText('2026-12-14T16:05:00.000Z')).toBeInTheDocument();
  });

  it("follows the server's clock, not this browser's, and turns over on the minute", () => {
    // This browser thinks it is 2030; the server knows better.
    vi.useFakeTimers({ now: new Date('2030-01-01T00:00:20Z') });
    renderUi(<Clock />, {
      session: { clockFrozen: false, serverTime: '2026-12-14T16:05:20Z' },
    });
    expect(screen.getByText('2026-12-14T16:05:00.000Z')).toBeInTheDocument();

    act(() => {
      vi.advanceTimersByTime(39_000);
    });
    expect(screen.getByText('2026-12-14T16:05:00.000Z')).toBeInTheDocument();

    act(() => {
      vi.advanceTimersByTime(1000);
    });
    expect(screen.getByText('2026-12-14T16:06:00.000Z')).toBeInTheDocument();
  });

  it('ticks every second when asked to', () => {
    vi.useFakeTimers({ now: new Date('2026-12-14T16:05:00Z') });
    renderUi(<Clock intervalMs={1000} />, {
      session: { clockFrozen: false, serverTime: '2026-12-14T16:05:00Z' },
    });
    act(() => {
      vi.advanceTimersByTime(3000);
    });
    expect(screen.getByText('2026-12-14T16:05:03.000Z')).toBeInTheDocument();
  });
});
