import { createSampleStore } from '@/lib/sampleStore';
import { samplePeople } from '@/shared/ds';
import { filmState, isSearchMatch } from './filmState';
import { sampleFilms, sampleFridayPick, sampleRequests } from './moviesFixtures';
import type { Film, FilmRequest } from './moviesFixtures';

interface Movies {
  requests: Readonly<Record<string, FilmRequest>>;
  fridayId: string;
  search: string;
}

const store = createSampleStore<Movies>({
  requests: sampleRequests,
  fridayId: sampleFridayPick,
  search: '',
});

/**
The films as every Movies tile sees them: who asked for what, the film for
Friday, and what is typed in the search box. Everything lasts while the app
is open until the movie library is connected.
*/
export function useMovies() {
  const movies = store.useValue();
  return {
    ...movies,
    /**
    The films the search box leaves.
    */
    found: sampleFilms.filter((film) => isSearchMatch(film, movies.search)),
    stateOf: (film: Film) => filmState(film, movies.requests[film.id]),
    asker: (film: Film) =>
      samplePeople.find((person) => person.id === movies.requests[film.id]?.askedBy),
    setSearch: (search: string) => {
      store.change((previous) => ({ ...previous, search }));
    },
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
