import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { useLiveUpdates } from './useLiveUpdates';

/**
The stream as the hook sees it: something to listen to and to close.
*/
class FakeStream extends EventTarget {
  static last: FakeStream | undefined;
  isClosed = false;
  constructor(readonly url: string) {
    super();
    FakeStream.last = this;
  }
  close() {
    this.isClosed = true;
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
