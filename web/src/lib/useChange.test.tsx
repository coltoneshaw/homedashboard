import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { refuse, stubApi } from '@/test/stubApi';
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
