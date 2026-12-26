import { IconBarbell } from '@tabler/icons-react';
import { defineSheet } from '@/shared/board';
import type { AddAction } from '@/shared/board';
import { WorkoutAddSheet } from './WorkoutAddSheet';

/**
The dock's Add for fitness: a workout, off until a parent turns it on.
*/
export const workoutAddSheet = defineSheet({
  id: 'fitness.addWorkout',
  Component: WorkoutAddSheet,
});

export const fitnessAdds: readonly AddAction[] = [
  {
    id: 'fitness.workout',
    label: 'Workout',
    icon: IconBarbell,
    sheet: workoutAddSheet.id,
    who: 'parents',
    rank: 80,
    isOffAtFirst: true,
  },
];
