import { useChange } from '@/lib/useChange';

/**
A parent's answer to a film that is waiting: yes approves the ask, no turns
it down. Each answers the film as it now stands, and the film's queries are
read again, so a sheet and a queue show where it went. A parent's PIN is
asked for by the app when the screen needs it; nothing here handles it.
*/
export function useAnswerFilm() {
  const yes = useChange('POST /movies/films/{id}/yes', (id: number) => ({ path: { id } }));
  const no = useChange('POST /movies/films/{id}/no', (id: number) => ({ path: { id } }));
  return { yes, no };
}
