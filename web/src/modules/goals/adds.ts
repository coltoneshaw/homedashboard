import { IconTarget } from '@tabler/icons-react';
import { defineSheet } from '@/shared/board';
import type { AddAction } from '@/shared/board';
import { GoalAddSheet } from './GoalAddSheet';

/**
The dock's Add for goals: a goal.
*/
export const goalAddSheet = defineSheet({ id: 'goals.addGoal', Component: GoalAddSheet });

export const goalsAdds: readonly AddAction[] = [
  {
    id: 'goals.goal',
    label: 'Goal',
    icon: IconTarget,
    sheet: goalAddSheet.id,
    who: 'parents',
    rank: 70,
  },
];
