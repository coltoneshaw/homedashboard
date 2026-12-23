import { createSampleStore } from '@/lib/sampleStore';
import { samplePeople } from '@/shared/ds';
import { filmState } from './filmState';
import { sampleFilms, sampleFridayPick, sampleRequests } from './moviesFixtures';
import type { Film, FilmRequest } from './moviesFixtures';

interface Movies {
  requests: Readonly<Record<string, FilmRequest>>;
  fridayId: string;
}

const store = createSampleStore<Movies>({
  requests: sampleRequests,
  fridayId: sampleFridayPick,
});

/**
The films as every Movies tile sees them: who asked for what, the film for
Friday. Everything lasts while the app
is open until the movie library is connected.
*/
export function useMovies() {
  const movies = store.useValue();
  return {
    ...movies,
    found: sampleFilms,
    stateOf: (film: Film) => filmState(film, movies.requests[film.id]),
    asker: (film: Film) =>
      samplePeople.find((person) => person.id === movies.requests[film.id]?.askedBy),
    setFriday: (fridayId: string) => {
      store.change((previous) => ({ ...previous, fridayId }));
    },
    ask: (filmId: string, personId: number) => {
      store.change((previous) => ({
        ...previous,
        requests: { ...previous.requests, [filmId]: { askedBy: personId, status: 'waiting' } },
      }));
    },
    answer: (filmId: string, status: FilmRequest['status']) => {
      store.change((previous) => {
        const request = previous.requests[filmId];
        return request
          ? { ...previous, requests: { ...previous.requests, [filmId]: { ...request, status } } }
          : previous;
      });
    },
  };
}
