import type { Film, FilmRequest } from './moviesFixtures';

/**
Where a film stands for the family: ready at home, free to ask for, waiting
for a parent, on its way, or turned down.
*/
export type FilmState = 'home' | 'available' | 'waiting' | 'coming' | 'declined';

/**
Works out where a film stands from its shelf and any request made for it.
*/
export function filmState(film: Film, request: FilmRequest | undefined): FilmState {
  return film.shelf === 'home' ? 'home' : (request?.status ?? 'available');
}

/**
The short word shown on a poster for a film that has been asked for.
*/
export function stateWord(state: FilmState): string | undefined {
  switch (state) {
    case 'home':
    case 'available': {
      return undefined;
    }
    case 'waiting': {
      return 'Waiting';
    }
    case 'coming': {
      return 'On its way';
    }
    case 'declined': {
      return 'Not this one';
    }
  }
}

/**
Whether a film can be asked for: one not at home, not already waiting and
not on its way. A film a parent turned down can be asked for again.
*/
export function canAsk(state: string): boolean {
  return state === 'available' || state === 'declined';
}
