import { IconTarget } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { goalAddSheet, goalsAdds } from './adds';
import { usePlusTaps } from './usePlusTaps';
import { GoalsPage } from './GoalsPage';
import { ResetPage } from './ResetPage';
import {
  aboutWidget,
  datesWidget,
  activityWidget,
  allWidget,
  dueWidget,
  goalSheet,
  goalWidget,
  keptWidget,
  historyWidget,
  moneyGoalsWidget,
  myGoalsWidget,
  paceWidget,
  peopleWidget,
  recordWidget,
  stepsWidget,
  noteWidget,
  streaksWidget,
  summaryWidget,
  yearWidget,
} from './widgets';
import { YearPage } from './YearPage';
import { GoalsAdmin } from './GoalsAdmin';
import { YearAdmin } from './YearAdmin';

/**
The family's goals: the year's word, each goal as a tile that can go on any
board, the goal full screen, Our year and the Sunday reset.
*/
export const goalsModule = defineModule({
  id: 'goals',
  name: 'Goals',
  nav: { to: '/goals', label: 'Goals', icon: IconTarget },
  routes: [
    { path: '/goals/year', Component: YearPage, title: 'Our year', parent: '/goals' },
    { path: '/goals/reset', Component: ResetPage, title: 'Sunday reset', parent: '/goals' },
    { path: '/goals/:personId?', Component: GoalsPage },
  ],
  widgets: [
    yearWidget,
    goalWidget,
    keptWidget,
    myGoalsWidget,
    moneyGoalsWidget,
    recordWidget,
    historyWidget,
    paceWidget,
    peopleWidget,
    stepsWidget,
    aboutWidget,
    summaryWidget,
    noteWidget,
    streaksWidget,
    datesWidget,
    allWidget,
    dueWidget,
    activityWidget,
  ],
  sheets: [goalSheet, goalAddSheet],
  adds: goalsAdds,
  usePlusTaps,
  admin: [
    {
      path: 'goals',
      group: 'goals',
      label: 'Goals',
      about: 'Every goal on the wall, its pillar and its owner.',
      Component: GoalsAdmin,
    },
    {
      path: 'year',
      group: 'goals',
      label: 'Our year',
      about: 'The year’s word, statement, question and pillars.',
      Component: YearAdmin,
    },
  ],
});
