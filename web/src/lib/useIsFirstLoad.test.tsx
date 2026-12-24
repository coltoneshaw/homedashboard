import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it } from 'vitest';
import { useIsFirstLoad } from './useIsFirstLoad';

function setup() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  const { result } = renderHook(() => useIsFirstLoad(), { wrapper });
  return { client, result };
}

const noop = () => undefined;

/**
A read the test answers when it chooses.
*/
function held() {
  let resolve: (value: string) => void = noop;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- this TypeScript lib has no Promise.withResolvers
  const promise = new Promise<string>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}

describe('useIsFirstLoad', () => {
  it('is busy with a read that has not answered, and not once it has', async () => {
    const { client, result } = setup();
    const server = held();
    // The first render is busy, and clears one notify tick after it.
    expect(result.current).toBe(true);
    await waitFor(() => {
      expect(result.current).toBe(false);
    });
    act(() => {
      void client.query({ queryKey: ['read'], queryFn: () => server.promise });
    });
    await waitFor(() => {
      expect(result.current).toBe(true);
    });
    await act(async () => {
      server.resolve('done');
      await server.promise;
    });
    await waitFor(() => {
      expect(result.current).toBe(false);
    });
  });

  it('is not busy while a read that has its answer asks again', async () => {
    const { client, result } = setup();
    client.setQueryData(['read'], 'first');
    await waitFor(() => {
      expect(result.current).toBe(false);
    });
    const server = held();
    act(() => {
      void client.query({ queryKey: ['read'], queryFn: () => server.promise, staleTime: 0 });
    });
    await waitFor(() => {
      expect(client.isFetching()).toBe(1);
    });
    expect(result.current).toBe(false);
    await act(async () => {
      server.resolve('again');
      await server.promise;
    });
  });
});
