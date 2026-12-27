import { IconMovie } from '@tabler/icons-react';
import { defineSheet } from '@/shared/board';
import type { AddAction } from '@/shared/board';
import { FilmFindSheet } from './FilmFindSheet';

/**
The dock's Add for movies: finding a film to ask for.
*/
export const filmFindSheet = defineSheet({ id: 'movies.find', Component: FilmFindSheet });

/**
What movies offers on the dock's Add.
*/
export const moviesAdds: readonly AddAction[] = [
  {
    id: 'movies.film',
    label: 'Movie',
    icon: IconMovie,
    sheet: filmFindSheet.id,
    who: 'anyone',
    rank: 60,
  },
];
