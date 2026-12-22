import type { Goal } from './goalsFixtures';
import { displaysFor } from './parts/goalProgress';
import type { GoalDisplay } from './parts/goalProgress';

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
