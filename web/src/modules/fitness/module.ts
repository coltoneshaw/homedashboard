import { IconBarbell } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { fitnessAdds, workoutAddSheet } from './adds';
import { FitnessAdmin } from './FitnessAdmin';
import { FitnessPage } from './FitnessPage';
import { LiftPage } from './LiftPage';
import { milesThisWeek, workoutsThisWeek } from './readyTiles';
import {
  doneWidget,
  liftsWidget,
  liftWidget,
  logWidget,
  nextWidget,
  peopleWidget,
  weekWidget,
  workoutSheet,
} from './widgets';

/**
Each parent's training week. The server half is in `internal/fitness`.
*/
export const fitnessModule = defineModule({
  id: 'fitness',
  name: 'Fitness',
  nav: { to: '/fitness', label: 'Fitness', icon: IconBarbell },
  routes: [
    { path: '/fitness', Component: FitnessPage },
    { path: '/fitness/lift', Component: LiftPage, title: 'Lift', parent: '/fitness' },
  ],
  widgets: [doneWidget, weekWidget, logWidget, peopleWidget, liftsWidget, nextWidget, liftWidget],
  sheets: [workoutSheet, workoutAddSheet],
  readyTiles: [milesThisWeek, workoutsThisWeek],
  adds: fitnessAdds,
  admin: [
    {
      path: 'fitness',
      group: 'everyday',
      label: 'Fitness',
      about: 'The weight unit and the bar.',
      Component: FitnessAdmin,
    },
  ],
});
