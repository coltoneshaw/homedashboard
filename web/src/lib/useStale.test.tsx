import { QueryClient, QueryClientProvider, QueryObserver } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from './api';
import { markStreamDown, markStreamUp } from './liveState';
import { useStaleFor } from './useStale';

const SECOND = 1000;

const watching: (() => void)[] = [];

function mount(failure?: Error) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  if (failure) {
    // Someone is showing the read: an observer, as a tile's hook is.
    const observer = new QueryObserver(client, {
      queryKey: ['tiles'],
      queryFn: () => {
        throw failure;
      },
    });
    watching.push(observer.subscribe(() => undefined));
  }
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  return renderHook(() => useStaleFor(), { wrapper });
}

function pass(seconds: number) {
  return act(async () => {
    await vi.advanceTimersByTimeAsync(seconds * SECOND);
  });
}

describe('useStaleFor', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    for (const stop of watching.splice(0)) stop();
    markStreamUp();
    vi.useRealTimers();
  });

  it('says nothing while the wall is in step', async () => {
    const view = mount();
    await pass(600);
    expect(view.result.current).toBeUndefined();
  });

  it.each([
    { what: 'just under a minute', seconds: 55, stale: false },
    { what: 'a minute and a look (it looks every 5 seconds)', seconds: 65, stale: true },
    { what: 'ten minutes', seconds: 600, stale: true },
  ])('says so after the stream has been down $what: $stale', async ({ seconds, stale }) => {
    const view = mount();
    act(() => {
      markStreamDown(Date.now());
    });
    await pass(seconds);
    if (stale) expect(view.result.current).toBeGreaterThanOrEqual(seconds * SECOND - 5 * SECOND);
    else expect(view.result.current).toBeUndefined();
  });

  it('goes the moment the stream is heard again', async () => {
    const view = mount();
    act(() => {
      markStreamDown(Date.now());
    });
    await pass(120);
    expect(view.result.current).toBeDefined();
    act(() => {
      markStreamUp();
    });
    expect(view.result.current).toBeUndefined();
  });

  it('counts from when the stream first dropped, not from each retry', async () => {
    const view = mount();
    act(() => {
      markStreamDown(Date.now());
    });
    await pass(40);
    act(() => {
      markStreamDown(Date.now());
    });
    await pass(25);
    expect(view.result.current).toBeDefined();
  });

  it.each([
    { what: 'no answer at all', error: new TypeError('Failed to fetch'), stale: true },
    { what: 'a 503', error: new ApiError(503, 'Unavailable'), stale: true },
    { what: 'a 500', error: new ApiError(500, 'Broken'), stale: true },
    { what: 'a 403', error: new ApiError(403, 'This needs a parent.'), stale: false },
    { what: 'a 404', error: new ApiError(404, 'Not found'), stale: false },
    { what: 'a 423', error: new ApiError(423, 'Locked'), stale: false },
  ])('after a minute of reads failing with $what: stale is $stale', async ({ error, stale }) => {
    const view = mount(error);
    await pass(90);
    if (stale) expect(view.result.current).toBeGreaterThanOrEqual(60 * SECOND);
    else expect(view.result.current).toBeUndefined();
  });

  it('says nothing for a read that failed a moment ago', async () => {
    const view = mount(new TypeError('Failed to fetch'));
    await pass(30);
    expect(view.result.current).toBeUndefined();
  });

  it('stops counting a failing read once nothing asks for it', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const observer = new QueryObserver(client, {
      queryKey: ['tiles'],
      queryFn: () => {
        throw new ApiError(503, 'Unavailable');
      },
      refetchInterval: 10 * SECOND,
    });
    watching.push(observer.subscribe(() => undefined));
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    const view = renderHook(() => useStaleFor(), { wrapper });
    await pass(90);
    expect(view.result.current).toBeGreaterThanOrEqual(60 * SECOND);
    act(() => {
      observer.setOptions({
        queryKey: ['tiles'],
        queryFn: () => {
          throw new ApiError(503, 'Unavailable');
        },
        enabled: false,
      });
    });
    await pass(10);
    expect(view.result.current).toBeUndefined();
  });
});
