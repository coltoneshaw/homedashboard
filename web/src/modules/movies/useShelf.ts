import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('movies');

type Shelf = 'new' | 'home' | 'coming' | 'waiting';

// One shelf's read, the same key and fetch for its films and for its queue.
const shelfQuery = (shelf: Shelf) => ({
  queryKey: keys.list({ shelf }),
  queryFn: () => api('GET /movies/films', { query: { shelf } }),
});

/**
A shelf of films the reader may see, in the order the server keeps them. A
shelf nothing has filled is an empty list, not an error.
*/
export function useShelf(shelf: Shelf) {
  return useQuery({
    ...shelfQuery(shelf),
    select: (answer) => answer.films,
  });
}

/**
A queue of films the reader may see, Waiting for a parent or On its way, with
the films Seerr could not get apart, as the server answers them (on the coming
shelf, and only for a parent).
*/
export function useQueue(shelf: 'coming' | 'waiting') {
  return useQuery({
    ...shelfQuery(shelf),
    select: (answer) => ({ films: answer.films, failed: answer.failed ?? [] }),
  });
}
