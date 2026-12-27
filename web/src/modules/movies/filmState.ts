import type { Film } from '@/lib/wire';

/**
Where a film stands for the family: ready at home, free to ask for, waiting
for a parent, on its way, or turned down.
*/
export type FilmState = Film['state'];

/**
The short word said beside a film that has been asked for, on a poster or a
search row.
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
export function canAsk(state: FilmState): boolean {
  return state === 'available' || state === 'declined';
}
