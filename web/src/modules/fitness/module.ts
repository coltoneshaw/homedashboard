import { IconBarbell } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { FitnessPage } from './FitnessPage';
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
  routes: [{ path: '/fitness', Component: FitnessPage }],
  widgets: [doneWidget, weekWidget, logWidget, peopleWidget, liftsWidget, nextWidget, liftWidget],
  sheets: [workoutSheet],
});
