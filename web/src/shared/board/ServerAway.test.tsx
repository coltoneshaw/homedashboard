import { onlineManager } from '@tanstack/react-query';
import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/lib/api';
import { ASK_AGAIN_EVERY, SAY_AFTER } from '@/lib/serverAway';
import { Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { renderUi, stubApi } from '@/test/renderUi';
import { useProbe } from '@/test/useProbe';
import { ServerAway } from './ServerAway';

function Read({ ask, name }: { ask: () => Promise<string>; name: string }) {
  const query = useProbe(ask, name);
  return <QueryState query={query}>{(words) => <Text>{words}</Text>}</QueryState>;
}

// A page of two reads under the shell's line.
function Page({ ask }: { ask: () => Promise<string> }) {
  return (
    <>
      <ServerAway />
      <Read ask={ask} name="first" />
      <Read ask={() => Promise.resolve('Second')} name="second" />
    </>
  );
}

const AWAY = 'Cannot reach the server. Trying again.';

function hangs(): Promise<string> {
  return new Promise<string>(() => undefined);
}

function unreachable(): Promise<string> {
  return Promise.reject(new ApiError(0, 'The server cannot be reached.'));
}

async function wait(ms: number) {
  await act(() => vi.advanceTimersByTimeAsync(ms));
}

describe('ServerAway with QueryState', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    // The shell's own reads answer, so only the page's reads are in question.
    stubApi({});
  });
  afterEach(() => {
    vi.useRealTimers();
    onlineManager.setOnline(true);
  });

  it.each([
    {
      what: 'a read that hangs, under the limit',
      ask: hangs,
      after: SAY_AFTER - 100,
      isAway: false,
    },
    { what: 'a read that hangs, past the limit', ask: hangs, after: SAY_AFTER + 100, isAway: true },
    { what: 'nothing answering', ask: unreachable, after: 0, isAway: true },
  ])('$what: the page waits quietly and says it once', async ({ ask, after, isAway }) => {
    renderUi(<Page ask={ask} />);
    await wait(after);
    await wait(0);
    expect(screen.queryAllByText(AWAY)).toHaveLength(isAway ? 1 : 0);
    expect(screen.getByText('Loading')).toBeInTheDocument();
    expect(screen.getByText('Second')).toBeVisible();
  });

  it('offline says so at once, and loads when back online', async () => {
    onlineManager.setOnline(false);
    renderUi(<Page ask={() => Promise.resolve('First')} />);
    await wait(0);
    expect(screen.getByText(AWAY)).toBeVisible();
    act(() => {
      onlineManager.setOnline(true);
    });
    await wait(0);
    await wait(0);
    expect(screen.getByText('First')).toBeVisible();
    expect(screen.queryByText(AWAY)).toBeNull();
  });

  it('nothing answering is asked again until it loads', async () => {
    const ask = vi.fn<() => Promise<string>>();
    ask.mockRejectedValue(new ApiError(0, 'The server cannot be reached.'));
    renderUi(<Page ask={ask} />);
    await wait(0);
    expect(screen.getByText(AWAY)).toBeVisible();
    ask.mockResolvedValue('First');
    await wait(ASK_AGAIN_EVERY + 100);
    await wait(0);
    expect(screen.getByText('First')).toBeVisible();
    expect(screen.queryByText(AWAY)).toBeNull();
  });

  it('a refusal says the server sentence and is not asked again', async () => {
    const ask = vi.fn<() => Promise<string>>();
    ask.mockRejectedValue(new ApiError(403, 'Only a parent can see this.'));
    renderUi(<Page ask={ask} />);
    await wait(ASK_AGAIN_EVERY * 2);
    expect(screen.getByText('Only a parent can see this.')).toBeVisible();
    expect(screen.queryByText(AWAY)).toBeNull();
    expect(ask).toHaveBeenCalledOnce();
  });

  it('keeps what it showed when a refetch cannot reach the server', async () => {
    const ask = vi.fn<() => Promise<string>>();
    ask.mockResolvedValue('First');
    const { client } = renderUi(<Page ask={ask} />);
    await wait(0);
    ask.mockRejectedValue(new ApiError(0, 'The server cannot be reached.'));
    await act(() => client.refetchQueries({ queryKey: ['first'] }));
    await wait(0);
    expect(screen.getByText(AWAY)).toBeVisible();
    expect(screen.getByText('First')).toBeVisible();
  });
});
