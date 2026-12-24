import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';

const keys = keysFor('movies');

/**
This Friday's film as the server answers it: picked and named, picked but not
named to this reader, or not picked.
*/
export function useFriday() {
  return useQuery({
    queryKey: keys.list({ friday: 'pick' }),
    queryFn: () => api('GET /movies/friday'),
  });
}

/**
The most films one page of the picker asks for, and how many each "Show more"
adds. The server's limit is 1 to 100.
*/
export const PICKER_PAGE = 20;
const PICKER_MOST = 100;

/**
The films a Friday pick accepts, as the server lists them for this reader.
`limit` grows by a page at a time; `hasMore` is true while a full page came
back and the server may hold more.
*/
export function useFridayFilms(limit: number) {
  const query = useQuery({
    queryKey: keys.list({ shelf: 'friday', limit }),
    queryFn: () => api('GET /movies/films', { query: { shelf: 'friday', limit } }),
    placeholderData: (previous) => previous,
  });
  const count = query.data?.films.length ?? 0;
  return { query, hasMore: count >= limit && limit < PICKER_MOST };
}

/**
Picks the film for Friday on behalf of a person. The server answers the pick as
it now stands, and refuses a film that cannot be picked in its own sentence.
*/
export function usePickFriday() {
  return useChange('PUT /movies/friday', (pick: { filmId: number; personId: number }) => ({
    body: pick,
  }));
}
