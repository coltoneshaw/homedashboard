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
The everyday tiles: a note, a countdown, a number, day squares and progress
a parent fills in, and the clock, the news and stocks. No screen of its own;
they go on any board.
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
