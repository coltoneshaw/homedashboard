import { defineModule } from '@/shared/board';
import { countdownWidget, noteWidget, numberWidget, progressWidget } from './widgets';

/**
The tiles a parent fills in themselves: a note, a countdown, a number,
progress. No screen of its own; they go on any board.
*/
export const basicsModule = defineModule({
  id: 'basics',
  name: 'Basic tiles',
  widgets: [noteWidget, countdownWidget, numberWidget, progressWidget],
});
