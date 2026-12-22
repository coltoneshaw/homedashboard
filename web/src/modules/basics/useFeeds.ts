import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import type { NewsHeadlines, StockQuotes } from '@/lib/wire';

const basicsKeys = keysFor('basics');

/**
The headlines from one feed. An empty feed asks for the module's default.
*/
export function useHeadlines(source: string, count: number) {
  return useQuery<NewsHeadlines>({
    queryKey: basicsKeys.sub('news', { source, count }),
    queryFn: () =>
      api('GET /news/headlines', {
        query: { count, ...(source !== '' && { source }) },
      }),
    staleTime: 5 * 60_000,
  });
}

/**
The prices of some symbols, one on each line of `symbols`. Nothing typed
asks for the module's default symbols.
*/
export function useQuotes(symbols: readonly string[]) {
  return useQuery<StockQuotes>({
    queryKey: basicsKeys.sub('stocks', { symbols: symbols.join(',') }),
    queryFn: () =>
      api('GET /stocks/quotes', {
        query: symbols.length === 0 ? {} : { symbols: symbols.join(',') },
      }),
    staleTime: 30_000,
    refetchInterval: 60_000,
  });
}
