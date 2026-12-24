import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { refuse, stubApi } from '@/test/stubApi';
import { PadClosed } from './api';
import { holdParentAsk } from './parentPin';
import type { ChoreJobInput } from './wire';
import { nextReaderTurn } from './readerTurn';
import { useChange } from './useChange';

const held = ['notices', 'list'] as const;

/**
A promise and the way to settle it, for an answer the test lets go.
*/
function later() {
  let resolve: (() => void) | undefined;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
  const promise = new Promise<void>((done) => {
    resolve = done;
  });
  return {
    promise,
    resolve: () => {
      resolve?.();
    },
  };
}

describe('a change that comes back', () => {
  it.each([
    { answer: 'refused', isNewReader: false, list: ['the parent’s notice'], isAfter: false },
    { answer: 'refused', isNewReader: true, list: undefined, isAfter: false },
    { answer: 'done', isNewReader: false, list: [], isAfter: true },
    { answer: 'done', isNewReader: true, list: undefined, isAfter: false },
  ] as const)(
    '$answer, the reader changed $isNewReader: the list is $list, after ran $isAfter',
    async ({ answer, isNewReader, list, isAfter }) => {
      const finished = later();
      stubApi({
        'DELETE /notices/{id}': async () => {
          await finished.promise;
          return answer === 'done'
            ? new Response(null, { status: 204 })
            : refuse(500, 'internal error');
        },
      });
      const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
      client.setQueryData(held, ['the parent’s notice']);
      const after = vi.fn();
      const wrapper = ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      );
      const { result } = renderHook(
        () =>
          useChange('DELETE /notices/{id}', (id: number) => ({ path: { id } }), {
            meanwhile: { key: held, apply: (): string[] => [] },
            after,
          }),
        { wrapper },
      );
      act(() => {
        result.current.mutate(7);
      });
      await waitFor(() => {
        expect(client.getQueryData(held)).toEqual([]);
      });
      if (isNewReader) {
        // Someone else signed in meanwhile: what the parent was sent is gone.
        nextReaderTurn(client);
        client.removeQueries({ queryKey: held });
      }
      act(() => {
        finished.resolve();
      });
      await waitFor(() => {
        expect(result.current.isPending).toBe(false);
      });
      expect(client.getQueryData(held)).toEqual(list);
      expect(after).toHaveBeenCalledTimes(isAfter ? 1 : 0);
    },
  );
});

describe('a PIN pad closed without a PIN', () => {
  const given: ChoreJobInput = {
    title: 'Wash the car',
    cadence: 'weekly',
    stars: 1,
    dayPart: 'anytime',
  };
  const NEEDED = { type: 'parent_needed' };

  function draw(reply: () => Response | Promise<Response>) {
    stubApi({ 'POST /chores/jobs': reply });
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    client.setQueryData(held, ['a job']);
    const topics = vi.spyOn(client, 'invalidateQueries');
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    const { result } = renderHook(
      () =>
        useChange('POST /chores/jobs', (job: ChoreJobInput) => ({ body: job }), {
          meanwhile: { key: held, apply: (): string[] => ['a new job'] },
        }),
      { wrapper },
    );
    return { client, result, topics };
  }

  it('is no failure: no error, no per-call error, the list put back, what it tells re-read', async () => {
    holdParentAsk(() => Promise.resolve());
    const { client, result, topics } = draw(() => refuse(403, 'A parent must.', NEEDED));
    const onError = vi.fn();
    const onSettled = vi.fn();
    act(() => {
      result.current.mutate(given, { onError, onSettled });
    });
    await waitFor(() => {
      expect(topics).toHaveBeenCalled();
    });
    await waitFor(() => {
      expect(result.current.isPending).toBe(false);
    });
    expect(result.current.error).toBeNull();
    expect(result.current.isError).toBe(false);
    expect(onError).not.toHaveBeenCalled();
    expect(onSettled).not.toHaveBeenCalled();
    expect(client.getQueryData(held)).toEqual(['a job']);
    holdParentAsk();
  });

  it('still rejects mutateAsync with it, so a dialog stays open with what was typed', async () => {
    holdParentAsk(() => Promise.resolve());
    const { result } = draw(() => refuse(403, 'A parent must.', NEEDED));
    let failure: unknown;
    await act(async () => {
      try {
        await result.current.mutateAsync(given);
      } catch (error: unknown) {
        failure = error;
      }
    });
    expect(failure).toBeInstanceOf(PadClosed);
    expect(result.current.isError).toBe(false);
    holdParentAsk();
  });

  it('leaves a real refusal as it was: an error, and the per-call onError heard', async () => {
    const { result } = draw(() => refuse(500, 'It broke.'));
    const onError = vi.fn();
    act(() => {
      result.current.mutate(given, { onError });
    });
    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });
    expect(result.current.error?.message).toBe('It broke.');
    expect(onError).toHaveBeenCalledTimes(1);
  });

  it.each([
    { second: 'has already failed for real', isStillRunning: false },
    { second: 'is still running', isStillRunning: true },
  ])(
    'leaves a newer write alone when an older one is closed: the newer $second',
    async ({ isStillRunning }) => {
      const pad = later();
      let shown = 0;
      holdParentAsk(() => {
        shown += 1;
        return pad.promise;
      });
      const secondAnswer = later();
      let sent = 0;
      const { result } = draw(async () => {
        sent += 1;
        // The first write needs a parent and waits on the pad; the second is the write's own answer.
        if (sent === 1) return refuse(403, 'A parent must.', NEEDED);
        if (isStillRunning) await secondAnswer.promise;
        return refuse(500, 'It broke for real.');
      });
      const outcome = async () => {
        try {
          await result.current.mutateAsync(given);
          return undefined;
        } catch (error: unknown) {
          return error;
        }
      };
      let first: Promise<unknown> | undefined;
      act(() => {
        first = outcome();
      });
      await waitFor(() => {
        expect(shown).toBe(1);
      });
      act(() => {
        result.current.mutate(given);
      });
      if (isStillRunning) {
        await waitFor(() => {
          expect(sent).toBe(2);
        });
      } else {
        await waitFor(() => {
          expect(result.current.isError).toBe(true);
        });
      }
      // The first write's pad is closed now.
      await act(async () => {
        pad.resolve();
        expect(await first).toBeInstanceOf(PadClosed);
      });
      if (isStillRunning) {
        expect(result.current.isPending).toBe(true);
        act(() => {
          secondAnswer.resolve();
        });
      }
      await waitFor(() => {
        expect(result.current.error?.message).toBe('It broke for real.');
      });
      expect(result.current.isError).toBe(true);
      holdParentAsk();
    },
  );
});
