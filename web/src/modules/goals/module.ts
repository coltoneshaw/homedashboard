import { IconTarget } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { GoalsPage } from './GoalsPage';
import { ResetPage } from './ResetPage';
import {
  goalSheet,
  goalWidget,
  keptWidget,
  moneyGoalsWidget,
  myGoalsWidget,
  yearWidget,
} from './widgets';
import { YearPage } from './YearPage';

/**
The family's goals: the year's word, each goal as a tile that can go on any
board, the goal full screen, Our year and the Sunday reset.
*/
export const goalsModule = defineModule({
  id: 'goals',
  name: 'Goals',
  nav: { to: '/goals', label: 'Goals', icon: IconTarget },
  routes: [
    { path: '/goals/year', Component: YearPage },
    { path: '/goals/reset', Component: ResetPage },
    { path: '/goals/:personId?', Component: GoalsPage },
  ],
  widgets: [yearWidget, goalWidget, keptWidget, myGoalsWidget, moneyGoalsWidget],
  sheets: [goalSheet],
});
