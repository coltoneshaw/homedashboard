import { BoardPage } from '@/shared/board';
import type { Placement } from '@/shared/board';

/**
How the Movies screen starts, one page on a wall: New releases across the top
row with a search box in its head; Friday's film and the requests across the
second, Waiting for a parent first; then what is at home across the third.
*/
const defaults: readonly Placement[] = [
  { id: 'movies.new', widget: 'movies.new', size: '6x1' },
  { id: 'movies.friday', widget: 'movies.friday', size: '2x1' },
  { id: 'movies.waiting', widget: 'movies.waiting', size: '2x1' },
  { id: 'movies.coming', widget: 'movies.coming', size: '2x1' },
  { id: 'movies.home', widget: 'movies.home', size: '6x1' },
];

/**
The Movies screen, a board: the film for Friday's
family movie night, what is ready to watch at home, and new releases the
kids can ask for. A request waits for a parent, who says yes or not this one.
*/
export function MoviesPage() {
  return <BoardPage board="movies" defaults={defaults} title="Movies" />;
}
