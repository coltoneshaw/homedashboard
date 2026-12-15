import { IconCircleCheck } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { ChoresPage } from './ChoresPage';
import { grabsSheet, grabsWidget, myJobsWidget, myStarsWidget, weekWidget } from './widgets';

/**
Jobs, the star bank and what stars buy.
*/
export const choresModule = defineModule({
  id: 'chores',
  name: 'Chores',
  nav: { to: '/chores', label: 'Chores', icon: IconCircleCheck },
  routes: [{ path: '/chores', Component: ChoresPage }],
  widgets: [grabsWidget, myJobsWidget, myStarsWidget, weekWidget],
  sheets: [grabsSheet],
});
