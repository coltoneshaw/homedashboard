import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { stubApi } from '@/test/renderUi';
import { health } from '@/test/wireFixtures';
import { resetNewVersion } from './newVersion';
import { useLiveUpdates } from './useLiveUpdates';

/**
The stream as the hook sees it: something to listen to and to close.
*/
class FakeStream extends EventTarget {
  static last: FakeStream | undefined;
  static opened = 0;
  isClosed = false;
  readyState = 1;
  constructor(readonly url: string) {
    super();
    FakeStream.last = this;
    FakeStream.opened++;
  }
  close() {
    this.isClosed = true;
    this.readyState = 2;
  }
  /**
  What the browser does with an answer that is not a stream, such as a 502:
  gives up for good (CLOSED) and says error.
  */
  refuse() {
    this.readyState = 2;
    this.dispatchEvent(new Event('error'));
  }
  /**
  What the browser does when a stream merely drops: tries again by itself.
  */
  drop() {
    this.readyState = 0;
    this.dispatchEvent(new Event('error'));
  }
  say(type: string, data: string) {
    this.dispatchEvent(new MessageEvent(type, { data }));
  }
}

function connect() {
  vi.stubGlobal('EventSource', FakeStream);
  const client = new QueryClient();
  const invalidated: unknown[] = [];
  vi.spyOn(client, 'invalidateQueries').mockImplementation((filters) => {
    invalidated.push(filters?.queryKey ?? 'everything');
    return Promise.resolve();
  });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  const view = renderHook(
    () => {
      useLiveUpdates();
    },
    { wrapper },
  );
  const stream = FakeStream.last;
  if (!stream) throw new Error('the hook opened no stream');
  return { stream, invalidated, view };
}

describe('useLiveUpdates', () => {
  afterEach(() => {
    FakeStream.last = undefined;
  });

  it('refetches the areas a change names, and nothing else', () => {
    const { stream, invalidated } = connect();
    expect(stream.url).toBe('/api/v1/events');
    stream.say('hello', '{"version":"dev"}');
    stream.say('ping', '{"at":"2026-12-14T10:05:00Z"}');
    expect(invalidated).toEqual([]);
    stream.say('change', '{"type":"board.updated","topics":["dashboard","modules"]}');
    expect(invalidated).toEqual([['dashboard'], ['modules']]);
  });

  it('refetches everything after the stream comes back', () => {
    const { stream, invalidated } = connect();
    stream.say('hello', '{"version":"dev"}');
    stream.say('hello', '{"version":"dev"}');
    expect(invalidated).toEqual(['everything']);
  });

  it('ignores a message it cannot read, and closes the stream when the screen goes', () => {
    const { stream, invalidated, view } = connect();
    stream.say('change', 'not json');
    stream.say('change', '{"type":"x"}');
    expect(invalidated).toEqual([]);
    view.unmount();
    expect(stream.isClosed).toBe(true);
  });
});

describe('useLiveUpdates for a browser nobody has enrolled', () => {
  afterEach(() => {
    FakeStream.last = undefined;
  });

  it('opens no stream until the browser is enrolled, then opens one', () => {
    vi.stubGlobal('EventSource', FakeStream);
    const client = new QueryClient();
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    const view = renderHook(
      ({ isEnrolled }) => {
        useLiveUpdates(isEnrolled);
      },
      { wrapper, initialProps: { isEnrolled: false } },
    );
    expect(FakeStream.last).toBeUndefined();
    view.rerender({ isEnrolled: true });
    expect(FakeStream.last?.url).toBe('/api/v1/events');
  });
});

function wait(ms: number) {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

describe('useLiveUpdates after the server goes away', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    // The longest of each jittered wait, so the steps below are exact.
    vi.spyOn(Math, 'random').mockReturnValue(1);
    FakeStream.opened = 0;
    resetNewVersion();
  });
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    FakeStream.last = undefined;
  });

  it.each([
    { name: 'half', random: 0, opensAfter: 500 },
    { name: 'all', random: 1, opensAfter: 1000 },
  ])('waits a random part of the step, at least half: $name', ({ random, opensAfter }) => {
    vi.spyOn(Math, 'random').mockReturnValue(random);
    const { stream } = connect();
    stream.refuse();
    wait(opensAfter - 1);
    expect(FakeStream.opened).toBe(1);
    wait(1);
    expect(FakeStream.opened).toBe(2);
  });

  it('opens the stream again after a proxy error, waiting longer each time', () => {
    const { stream } = connect();
    stream.say('hello', '{"version":"1"}');
    stream.refuse();
    wait(999);
    expect(FakeStream.opened).toBe(1);
    wait(1);
    expect(FakeStream.opened).toBe(2);
    FakeStream.last?.refuse();
    wait(1999);
    expect(FakeStream.opened).toBe(2);
    wait(1);
    expect(FakeStream.opened).toBe(3);
    FakeStream.last?.refuse();
    wait(4000);
    expect(FakeStream.opened).toBe(4);
  });

  it('starts again from one second once a stream says hello', () => {
    const { stream } = connect();
    stream.refuse();
    wait(1000);
    FakeStream.last?.refuse();
    wait(2000);
    FakeStream.last?.say('hello', '{"version":"1"}');
    FakeStream.last?.refuse();
    wait(1000);
    expect(FakeStream.opened).toBe(4);
  });

  it('leaves a dropped stream to the browser, which tries again by itself', () => {
    const { stream } = connect();
    stream.drop();
    wait(10_000);
    expect(FakeStream.opened).toBe(1);
    expect(stream.isClosed).toBe(false);
  });

  it.each([
    { name: 'shown again', wake: () => document.dispatchEvent(new Event('visibilitychange')) },
    { name: 'focused', wake: () => dispatchEvent(new Event('focus')) },
    { name: 'back online', wake: () => dispatchEvent(new Event('online')) },
  ])('opens a closed stream at once and asks the version when $name', async ({ wake }) => {
    let asked = 0;
    stubApi({
      'GET /health': () => {
        asked++;
        return health({ version: '1' });
      },
    });
    const { stream } = connect();
    stream.refuse();
    await act(async () => {
      wake();
      await Promise.resolve();
    });
    expect(FakeStream.opened).toBe(2);
    expect(asked).toBe(1);
  });

  it('opens a stream again when it has been silent past three pings', () => {
    const { stream } = connect();
    stream.say('hello', '{"version":"1"}');
    wait(60_000);
    expect(FakeStream.opened).toBe(1);
    wait(20_000);
    expect(FakeStream.opened).toBe(2);
    expect(stream.isClosed).toBe(true);
  });

  it('keeps a stream that pings', () => {
    const { stream } = connect();
    for (let ping = 0; ping < 6; ping++) {
      wait(20_000);
      stream.say('ping', '{}');
    }
    expect(FakeStream.opened).toBe(1);
  });
});
