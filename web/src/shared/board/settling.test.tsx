import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { dropWhatTheyWereSent, holdFor } from './forget';
import { SETTLING_CAP_MS, useIsSettling } from './settling';
import { useTileAnswer } from './settlingFixtures';

/**
A client whose one active tile asks for `key` and is answered by `answer`,
held until the test lets it go, so a frame is looked at before it comes.
*/
function setup(answer: () => Promise<string>) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function Tile() {
    const found = useTileAnswer(answer);
    const isSettling = useIsSettling();
    return (
      <>
        <p>{found.data ?? 'empty box'}</p>
        <p>{isSettling ? 'settling' : 'settled'}</p>
      </>
    );
  }
  render(
    <QueryClientProvider client={client}>
      <Tile />
    </QueryClientProvider>,
  );
  return client;
}

function later() {
  const handles: { release?: (value: string) => void; fail?: (error: Error) => void } = {};
  const promise = new Promise<string>((resolve, reject) => {
    handles.release = resolve;
    handles.fail = reject;
  });
  return {
    promise,
    release: (value: string) => handles.release?.(value),
    fail: (error: Error) => handles.fail?.(error),
  };
}

/**
Lets the query cache tell the screen what changed (it does so on the next tick).
*/
async function tick() {
  await act(async () => {
    await new Promise((done) => {
      setTimeout(done, 0);
    });
  });
}

afterEach(() => {
  vi.useRealTimers();
});

describe('a screen settling on a new reader', () => {
  it('keeps the wall’s answer drawn when someone signs in at the bare wall, and swaps it in place', async () => {
    const asks = [later(), later()];
    let at = 0;
    const client = setup(() => asks[at++]?.promise ?? Promise.resolve(''));
    asks[0]?.release('what the wall was sent');
    expect(await screen.findByText('what the wall was sent')).toBeVisible();
    holdFor(client, null);
    // A page nobody is drawing holds a wall answer in the cache too.
    client.setQueryData(['money', 'budget'], { for: 'wall' });
    await act(async () => {
      dropWhatTheyWereSent(client, '3:kid', { refetch: true });
    });
    await tick();
    // That one is gone, so a page opened later never draws it to the kid.
    expect(client.getQueryData(['money', 'budget'])).toBeUndefined();
    // The wall's answer is still drawn while the kid's is on its way: no empty box.
    expect(screen.getByText('what the wall was sent')).toBeVisible();
    expect(screen.queryByText('empty box')).toBeNull();
    expect(screen.getByText('settled')).toBeVisible();
    await act(async () => {
      asks[1]?.release("Fi's own");
      await Promise.resolve();
    });
    expect(await screen.findByText("Fi's own")).toBeVisible();
  });

  it.each([
    { name: 'a parent to a kid', from: '1:parent', to: '3:kid' },
    { name: 'a kid to another kid', from: '3:kid', to: '4:kid' },
    { name: 'a parent to nobody', from: '1:parent', to: null },
  ])('drops at once and settles when $name', async ({ from, to }) => {
    const asks = [later(), later()];
    let at = 0;
    const client = setup(() => asks[at++]?.promise ?? Promise.resolve(''));
    asks[0]?.release("the last reader's numbers");
    expect(await screen.findByText("the last reader's numbers")).toBeVisible();
    holdFor(client, from);
    await act(async () => {
      dropWhatTheyWereSent(client, to, { refetch: true });
    });
    await tick();
    // Not for one frame: what the last reader was sent is gone, and the screen says it is settling.
    expect(screen.queryByText("the last reader's numbers")).toBeNull();
    expect(screen.getByText('settling')).toBeVisible();
    await act(async () => {
      asks[1]?.release('the new reader’s');
      await Promise.resolve();
    });
    expect(await screen.findByText('the new reader’s')).toBeVisible();
    expect(screen.getByText('settled')).toBeVisible();
  });

  it('ends at the cap when an answer is slow, with the old numbers still gone', async () => {
    vi.useFakeTimers();
    const asks = [later(), later()];
    let at = 0;
    const client = setup(() => asks[at++]?.promise ?? Promise.resolve(''));
    asks[0]?.release('parent numbers');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    holdFor(client, '1:parent');
    await act(async () => {
      dropWhatTheyWereSent(client, '3:kid', { refetch: true });
    });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(screen.getByText('settling')).toBeVisible();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(SETTLING_CAP_MS - 1);
    });
    expect(screen.getByText('settling')).toBeVisible();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2);
    });
    expect(screen.getByText('settled')).toBeVisible();
    expect(screen.queryByText('parent numbers')).toBeNull();
  });

  it('ends when an answer fails, and the old numbers are gone', async () => {
    const asks = [later(), later()];
    let at = 0;
    const client = setup(() => asks[at++]?.promise ?? Promise.resolve(''));
    asks[0]?.release('parent numbers');
    expect(await screen.findByText('parent numbers')).toBeVisible();
    holdFor(client, '1:parent');
    await act(async () => {
      dropWhatTheyWereSent(client, '3:kid', { refetch: true });
    });
    await tick();
    await act(async () => {
      asks[1]?.fail(new Error('internal error'));
      await Promise.resolve();
    });
    expect(await screen.findByText('settled')).toBeVisible();
    expect(screen.queryByText('parent numbers')).toBeNull();
  });

  it('is not the session: who the screen is stays', async () => {
    const client = setup(() => Promise.resolve('x'));
    client.setQueryData(qk.session.all(), { authenticated: true });
    holdFor(client, '1:parent');
    await act(async () => {
      dropWhatTheyWereSent(client, null, { refetch: true });
      await Promise.resolve();
    });
    expect(client.getQueryData(qk.session.all())).toEqual({ authenticated: true });
  });
});
