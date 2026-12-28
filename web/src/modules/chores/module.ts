import { IconCircleCheck } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { choreAddSheet, choresAdds } from './adds';
import { ChoresPage } from './ChoresPage';
import { jobsThisWeek, starsInTheBank } from './readyTiles';
import { TravelPage } from './travel/TravelPage';
import { grabsSheet, grabsWidget } from './widgets/grabs';
import { myJobsWidget } from './widgets/mine';
import { fourWeeksWidget } from './widgets/fourWeeks';
import { raceWidget } from './widgets/race';
import { personJobsWidget } from './widgets/person';
import { rewardsWidget } from './widgets/rewards';
import { starBankWidget } from './widgets/bank';
import { myStarsWidget } from './widgets/stars';
import { travelWidget } from './widgets/travel';
import { weekWidget } from './widgets/week';
import { wheelSheet } from './widgets/wheel';
import { personJobsSheet } from './widgets/personJobs';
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
    raceWidget,
    fourWeeksWidget,
    personJobsWidget,
    starBankWidget,
    grabsWidget,
    rewardsWidget,
    myJobsWidget,
    myStarsWidget,
    weekWidget,
    travelWidget,
  ],
  readyTiles: [jobsThisWeek, starsInTheBank],
  sheets: [grabsSheet, wheelSheet, choreAddSheet, personJobsSheet],
  adds: choresAdds,
  admin: [
    {
      path: 'chores',
      group: 'everyday',
      label: 'Chores',
      about: 'Jobs, who does them, how often, and their stars.',
      Component: ChoresAdmin,
    },
    {
      path: 'rewards',
      group: 'everyday',
      label: 'Rewards',
      about: 'What stars buy and what is on the spin wheel.',
      Component: RewardsAdmin,
    },
  ],
});
