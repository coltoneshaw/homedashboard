import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it } from 'vitest';
import { useIsFirstLoad } from './useIsFirstLoad';

function setup() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  return { client, wrapper };
}

function useBoth(read: () => Promise<string>) {
  useQuery({ queryKey: ['read'], queryFn: read });
  return useIsFirstLoad();
}

describe('useIsFirstLoad', () => {
  it('is busy with a read that has not answered, and not once it has', async () => {
    const { wrapper } = setup();
    let answer: (value: string) => void = () => undefined;
    const { result } = renderHook(
      () => useBoth(() => new Promise<string>((resolve) => (answer = resolve))),
      { wrapper },
    );
    await waitFor(() => expect(result.current).toBe(true));
    await act(async () => {
      answer('done');
    });
    await waitFor(() => expect(result.current).toBe(false));
  });

  it('is not busy while a read that has its answer asks again', async () => {
    const { client, wrapper } = setup();
    let release: () => void = () => undefined;
    let calls = 0;
    const { result } = renderHook(
      () =>
        useBoth(() => {
          calls += 1;
          if (calls === 1) return Promise.resolve('first');
          return new Promise<string>((resolve) => (release = () => resolve('again')));
        }),
      { wrapper },
    );
    await waitFor(() => expect(client.getQueryData(['read'])).toBe('first'));
    await waitFor(() => expect(result.current).toBe(false));
    void act(() => client.invalidateQueries({ queryKey: ['read'] }));
    await waitFor(() => expect(client.isFetching()).toBe(1));
    expect(result.current).toBe(false);
    await act(async () => {
      release();
    });
  });
});
