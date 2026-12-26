import { useChange } from '@/lib/useChange';

/**
A parent's ask to Seerr again for a film whose request failed. It answers the
film as it now stands, and what the route tells is read again, so the sheet
and the failed notice follow. A parent's PIN is asked for by the app when the
screen needs it; nothing here handles it.
*/
export function useRetryFilm() {
  return useChange('POST /movies/films/{id}/retry', (id: number) => ({ path: { id } }));
}
