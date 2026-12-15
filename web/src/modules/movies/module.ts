import { IconMovie } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { MoviesPage } from './MoviesPage';
import {
  comingWidget,
  filmSheet,
  fridayWidget,
  homeShelfWidget,
  newShelfWidget,
  sampleFilmsWidget,
  searchWidget,
  waitingWidget,
} from './widgets';

/**
What to watch, and asking for it.
*/
export const moviesModule = defineModule({
  id: 'movies',
  name: 'Movies',
  nav: { to: '/movies', label: 'Movies', icon: IconMovie },
  routes: [{ path: '/movies', Component: MoviesPage }],
  widgets: [
    fridayWidget,
    searchWidget,
    homeShelfWidget,
    newShelfWidget,
    waitingWidget,
    comingWidget,
    sampleFilmsWidget,
  ],
  sheets: [filmSheet],
});
