import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('movies');

/**
A shelf of films the reader may see, in the order the server keeps them. A
shelf nothing has filled is an empty list, not an error.
*/
export function useShelf(shelf: 'new' | 'home' | 'coming' | 'waiting') {
  return useQuery({
    queryKey: keys.list({ shelf }),
    queryFn: () => api('GET /movies/films', { query: { shelf } }),
    select: (answer) => answer.films,
  });
}
