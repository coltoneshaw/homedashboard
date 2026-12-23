import { BoardPage } from '@/shared/board';
import type { Placement } from '@/shared/board';

/**
How the Movies screen starts: Friday's film and the requests down the left,
the two shelves on the right, the search box under Friday's film.
*/
const defaults: readonly Placement[] = [
  { id: 'movies.friday', widget: 'movies.friday', size: '2x2' },
  { id: 'movies.waiting', widget: 'movies.waiting', size: '2x1' },
  { id: 'movies.coming', widget: 'movies.coming', size: '2x1' },
  { id: 'movies.home', widget: 'movies.home', size: '4x2' },
  { id: 'movies.search', widget: 'movies.search', size: '2x1' },
  { id: 'movies.new', widget: 'movies.new', size: '4x2' },
];

/**
The Movies screen, a board drafted on sample data: the film for Friday's
family movie night, what is ready to watch at home, and new releases the
kids can ask for. A request waits for a parent, who says yes or not this one.
*/
export function MoviesPage() {
  return <BoardPage board="movies" defaults={defaults} title="Movies" />;
}
