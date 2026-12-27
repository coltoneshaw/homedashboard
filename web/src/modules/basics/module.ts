import { defineModule } from '@/shared/board';
import {
  clockWidget,
  countdownWidget,
  newsWidget,
  noteWidget,
  numberWidget,
  daySquaresWidget,
  progressWidget,
  stocksWidget,
} from './widgets';

/**
The tiles a parent fills in themselves: a note, a countdown, a number,
progress. No screen of its own; they go on any board.
*/
export const basicsModule = defineModule({
  id: 'basics',
  name: 'Basic tiles',
  widgets: [
    clockWidget,
    noteWidget,
    countdownWidget,
    numberWidget,
    daySquaresWidget,
    progressWidget,
    newsWidget,
    stocksWidget,
  ],
});
