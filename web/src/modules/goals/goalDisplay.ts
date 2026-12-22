import type { Goal } from './goalsFixtures';

/**
True when a goal has enough months behind it to draw as a chart over time.
*/
export function hasHistory(goal: Goal): boolean {
  return goal.history !== undefined && goal.history.length > 1;
}
