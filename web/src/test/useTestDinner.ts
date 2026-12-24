import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';

/**
A stand-in query for the tile container's own tests: a dinner, read from
what a module called dinner keeps in its settings, from a server the test
stubs. It is here because a query lives in a named hook, in tests too.
*/
export function useTestDinner() {
  return useQuery({
    queryKey: ['test', 'dinner'],
    queryFn: async () => {
      const dinner = await api('GET /modules/{id}/settings', { path: { id: 'dinner' } });
      return dinner.settings as { dishes: readonly string[] };
    },
    retry: false,
  });
}
