import { QueryClient, QueryObserver } from '@tanstack/react-query';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { FakeEventSource } from '@/test/fakeEventSource';
import { liveChange, liveHello, livePing } from '@/test/wireFixtures';
import { startLive } from './live';
import { qk } from './queryKeys';

afterEach(() => {
  vi.useRealTimers();
});

function start() {
  const client = new QueryClient();
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  const reload = vi.fn();
  const stop = startLive({ client, version: 'v1', reload });
  /**
  The roots asked for again so far; `*` stands for everything.
  */
  const invalidated = () =>
    invalidate.mock.calls.map(([filters]) =>
      filters?.queryKey === undefined ? '*' : String(filters.queryKey[0]),
    );
  return { client, reload, stop, invalidated };
}

describe('startLive', () => {
  it('opens one stream on the events endpoint', () => {
    start();
    expect(FakeEventSource.instances).toHaveLength(1);
    expect(FakeEventSource.latest().url).toBe('/api/v1/events');
  });

  it('does nothing on a hello from the version the page loaded with', () => {
    const { reload, invalidated } = start();
    FakeEventSource.latest().emit('hello', liveHello({ version: 'v1' }));
    expect(reload).not.toHaveBeenCalled();
    expect(invalidated()).toEqual([]);
  });

  it('reloads the page on a hello from a different version', () => {
    const { reload } = start();
    FakeEventSource.latest().emit('hello', liveHello({ version: 'v2' }));
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('asks again for the changed topics and for the assembled screens', () => {
    const { invalidated } = start();
    FakeEventSource.latest().emit('change', liveChange({ topics: ['todos', 'stars'] }));
    expect(new Set(invalidated())).toEqual(
      new Set(['todos', 'stars', 'today', 'dashboard', 'reset', 'people']),
    );
    expect(invalidated()).toHaveLength(6);
  });

  it('refetches a query under a changed topic and leaves the others alone', async () => {
    const { client } = start();
    const fetchTodos = vi.fn(() => Promise.resolve('todos'));
    const fetchMeals = vi.fn(() => Promise.resolve('meals'));
    // A screen showing both: each query is fetched once when it is first shown.
    const stopTodos = new QueryObserver(client, {
      queryKey: qk.todos.list({ personId: 3 }),
      queryFn: fetchTodos,
    }).subscribe(() => undefined);
    const stopMeals = new QueryObserver(client, {
      queryKey: qk.meals.all(),
      queryFn: fetchMeals,
    }).subscribe(() => undefined);
    await vi.waitFor(() => {
      expect(client.isFetching()).toBe(0);
    });

    FakeEventSource.latest().emit('change', liveChange({ topics: ['todos'] }));
    await vi.waitFor(() => {
      expect(fetchTodos).toHaveBeenCalledTimes(2);
    });
    expect(fetchMeals).toHaveBeenCalledTimes(1);
    stopTodos();
    stopMeals();
  });

  it('ignores a change that is not JSON', () => {
    const { invalidated } = start();
    FakeEventSource.latest().emit('change', 'not json');
    expect(invalidated()).toEqual([]);
  });

  it('asks for everything again when the stream comes back after an error', () => {
    const { invalidated } = start();
    const stream = FakeEventSource.latest();
    stream.emit('open');
    expect(invalidated()).toEqual([]);

    stream.emit('error');
    stream.emit('open');
    expect(invalidated()).toEqual(['*']);
  });

  it('keeps the stream while pings arrive and replaces it after a long silence', () => {
    vi.useFakeTimers();
    const { invalidated } = start();
    const first = FakeEventSource.latest();

    vi.advanceTimersByTime(60_000);
    first.emit('ping', livePing());
    vi.advanceTimersByTime(60_000);
    expect(first.closed).toBe(false);
    expect(FakeEventSource.instances).toHaveLength(1);

    vi.advanceTimersByTime(10_000);
    expect(first.closed).toBe(true);
    expect(FakeEventSource.instances).toHaveLength(2);

    // The new stream opening counts as coming back: everything is asked for.
    FakeEventSource.latest().emit('open');
    expect(invalidated()).toEqual(['*']);
  });

  it('closes the stream and stops watching when stopped', () => {
    vi.useFakeTimers();
    const { stop } = start();
    const stream = FakeEventSource.latest();
    stop();
    expect(stream.closed).toBe(true);

    vi.advanceTimersByTime(200_000);
    expect(FakeEventSource.instances).toHaveLength(1);
  });
});
