import { IconCircleCheck } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { ChoresPage } from './ChoresPage';
import { grabsSheet, grabsWidget, myJobsWidget, myStarsWidget, weekWidget } from './widgets';
import { ChoresAdmin } from './ChoresAdmin';
import { RewardsAdmin } from './RewardsAdmin';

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
  admin: [
    {
      path: 'chores',
      label: 'Chores',
      about: 'Jobs, who does them, how often, and their stars.',
      Component: ChoresAdmin,
    },
    {
      path: 'rewards',
      label: 'Rewards',
      about: 'What stars buy and what is on the spin wheel.',
      Component: RewardsAdmin,
    },
  ],
});
