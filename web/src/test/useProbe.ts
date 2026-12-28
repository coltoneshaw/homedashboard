import { useQuery } from '@tanstack/react-query';

/**
A bare query for testing the parts that draw one (`QueryState`): it asks
`ask` once per fetch, with no retries and the app's other defaults.
*/
export function useProbe<T>(ask: () => Promise<T>, name = 'probe') {
  return useQuery({ queryKey: [name], queryFn: ask, retry: false });
}
