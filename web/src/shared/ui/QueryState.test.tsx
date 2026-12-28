import { onlineManager } from '@tanstack/react-query';
import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/lib/api';
import { Text } from '@/shared/ds';
import { renderUi } from '@/test/renderUi';
import { useProbe } from '@/test/useProbe';
import { ASK_AGAIN_EVERY, QueryState, SAY_AFTER } from './QueryState';

function Probe({ ask }: { ask: () => Promise<string> }) {
  const query = useProbe(ask);
  return <QueryState query={query}>{(words) => <Text>{words}</Text>}</QueryState>;
}

const AWAY = 'Cannot reach the server';

function hangs(): Promise<string> {
  return new Promise<string>(() => undefined);
}

async function wait(ms: number) {
  await act(() => vi.advanceTimersByTimeAsync(ms));
}

describe('QueryState', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
    onlineManager.setOnline(true);
  });

  it.each([
    {
      what: 'under the limit shows the quiet loading state',
      after: SAY_AFTER - 100,
      isAway: false,
    },
    {
      what: 'past the limit says it cannot reach the server',
      after: SAY_AFTER + 100,
      isAway: true,
    },
  ])('a request that hangs $what', async ({ after, isAway }) => {
    renderUi(<Probe ask={hangs} />);
    await wait(after);
    expect(screen.queryByText(AWAY) !== null).toBe(isAway);
    expect(screen.queryByText('Loading') !== null).toBe(!isAway);
  });

  it('offline says so at once, and loads when back online', async () => {
    onlineManager.setOnline(false);
    renderUi(<Probe ask={() => Promise.resolve('Household')} />);
    await wait(0);
    expect(screen.getByText(AWAY)).toBeVisible();
    act(() => {
      onlineManager.setOnline(true);
    });
    await wait(0);
    expect(screen.getByText('Household')).toBeVisible();
    expect(screen.queryByText(AWAY)).toBeNull();
  });

  it('nothing answering is tried again until it loads', async () => {
    const ask = vi.fn<() => Promise<string>>();
    ask.mockRejectedValue(new ApiError(0, 'The server cannot be reached.'));
    renderUi(<Probe ask={ask} />);
    await wait(0);
    expect(screen.getByText(AWAY)).toBeVisible();
    ask.mockResolvedValue('Household');
    await wait(ASK_AGAIN_EVERY + 100);
    expect(screen.getByText('Household')).toBeVisible();
  });

  it('a refusal says the server sentence and is not asked again', async () => {
    const ask = vi.fn<() => Promise<string>>();
    ask.mockRejectedValue(new ApiError(403, 'Only a parent can see this.'));
    renderUi(<Probe ask={ask} />);
    await wait(ASK_AGAIN_EVERY * 2);
    expect(screen.getByText('Only a parent can see this.')).toBeVisible();
    expect(ask).toHaveBeenCalledOnce();
  });

  it('keeps what it showed when a refetch cannot reach the server', async () => {
    const ask = vi.fn<() => Promise<string>>();
    ask.mockResolvedValue('Household');
    const { client } = renderUi(<Probe ask={ask} />);
    await wait(0);
    ask.mockRejectedValue(new ApiError(0, 'The server cannot be reached.'));
    await act(() => client.refetchQueries({ queryKey: ['probe'] }));
    await wait(0);
    expect(screen.getByText(AWAY)).toBeVisible();
    expect(screen.getByText('Household')).toBeVisible();
  });
});
