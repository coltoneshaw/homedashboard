import { IconMovie } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { MoviesPage } from './MoviesPage';

/**
What to watch, and asking for it.
*/
export const moviesModule = defineModule({
  id: 'movies',
  name: 'Movies',
  nav: { to: '/movies', label: 'Movies', icon: IconMovie },
  routes: [{ path: '/movies', Component: MoviesPage }],
});
