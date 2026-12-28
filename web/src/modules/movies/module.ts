import { IconMovie } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { filmFindSheet, moviesAdds } from './adds';
import { MoviesPage } from './MoviesPage';
import { SeerrUsersAdmin } from './SeerrUsersAdmin';
import { FILM_SHEET } from './sheets';
import {
  comingWidget,
  filmSheet,
  fridayWidget,
  homeShelfWidget,
  newShelfWidget,
  searchWidget,
  shelfSheet,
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
  ],
  sheets: [filmSheet, shelfSheet, filmFindSheet],
  adds: moviesAdds,
  noticeSheets: { 'movies.failed': FILM_SHEET, 'movies.ready': FILM_SHEET },
  dismissibleNotices: ['movies.failed'],
  admin: [
    {
      path: 'seerr-users',
      group: 'everyday',
      label: 'Seerr users',
      about: 'Which person each Seerr user is.',
      Component: SeerrUsersAdmin,
    },
  ],
});
