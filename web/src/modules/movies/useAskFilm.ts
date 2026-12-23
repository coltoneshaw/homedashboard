import { useChange } from '@/lib/useChange';

/**
Asks for a film: a parent decides later. The server answers the film as it
now stands, and the film's queries are read again, so a sheet or a result
row shows who asked and that it waits.
*/
export function useAskFilm() {
  return useChange('POST /movies/films/{id}/ask', (id: number) => ({ path: { id } }));
}
