import { defineModule } from '@/shared/board';

/**
Each parent's training week. The server half is in `internal/fitness`; the
Workout screen and its tiles are built on top of this.
*/
export const fitnessModule = defineModule({
  id: 'fitness',
  name: 'Fitness',
});
