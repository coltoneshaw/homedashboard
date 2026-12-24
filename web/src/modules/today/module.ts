import { IconSun } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { leaveTimesWidget, tomorrowsPlanWidget } from './widgets';
import { todayBoard } from './todayBoard';
import { TodayPage } from './TodayPage';

/**
The family's day at a glance.
*/
export const todayModule = defineModule({
  id: 'today',
  name: 'Today',
  nav: { to: '/today', label: 'Today', icon: IconSun },
  routes: [
    {
      path: '/today',
      Component: TodayPage,
      board: todayBoard,
    },
  ],
  widgets: [leaveTimesWidget, tomorrowsPlanWidget],
});
