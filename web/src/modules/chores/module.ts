import { IconCircleCheck } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { ChoresPage } from './ChoresPage';
import { TravelPage } from './TravelPage';
import {
  grabsSheet,
  grabsWidget,
  myJobsWidget,
  myStarsWidget,
  personJobsWidget,
  rewardsWidget,
  starBankWidget,
  weekWidget,
  wheelSheet,
} from './widgets';
import { ChoresAdmin } from './ChoresAdmin';
import { RewardsAdmin } from './RewardsAdmin';

/**
Jobs, the star bank and what stars buy.
*/
export const choresModule = defineModule({
  id: 'chores',
  name: 'Chores',
  nav: { to: '/chores', label: 'Chores', icon: IconCircleCheck },
  routes: [
    { path: '/chores', Component: ChoresPage },
    { path: '/chores/travel', Component: TravelPage, title: 'Travel', parent: '/chores' },
  ],
  widgets: [
    personJobsWidget,
    starBankWidget,
    grabsWidget,
    rewardsWidget,
    myJobsWidget,
    myStarsWidget,
    weekWidget,
  ],
  sheets: [grabsSheet, wheelSheet],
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
