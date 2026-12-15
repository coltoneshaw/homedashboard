import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';

/**
A stand-in query for the tile container's own tests: a dinner from a server
the test stubs. It is here because a query lives in a named hook, in tests too.
*/
export function useTestDinner() {
  return useQuery({
    queryKey: ['test', 'dinner'],
    queryFn: () => apiJson<{ dishes: readonly string[] }>('GET', '/dinner'),
    retry: false,
  });
}
