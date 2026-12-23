import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('movies');

/**
One film as the server knows it. A film the reader may not see answers with
the server's own sentence, which the query carries as its error.
*/
export function useFilm(id: number) {
  return useQuery({
    queryKey: keys.detail(id),
    queryFn: () => api('GET /movies/films/{id}', { path: { id } }),
    retry: false,
  });
}
