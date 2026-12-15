import { displaysFor } from '@/shared/ds';
import type { GoalDisplay } from '@/shared/ds';
import type { Goal } from './goalsFixtures';

/**
True when a goal has enough months behind it to draw as a chart over time.
*/
export function hasHistory(goal: Goal): boolean {
  return goal.history !== undefined && goal.history.length > 1;
}

/**
How a goal is drawn: the family's choice, or the usual drawing for its kind.
*/
export function displayOf(goal: Goal): GoalDisplay {
  return goal.display ?? displaysFor(goal.progress, hasHistory(goal))[0] ?? 'number';
}
