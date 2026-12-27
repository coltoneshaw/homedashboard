import type { GoalYearMark } from '@/lib/wire';

/**
One cell of the year: a day, or a window for a goal that is not daily, as the server sends it.
*/
export type YearMark = GoalYearMark;

/**
What a window was.
*/
export type YearMarkKind = GoalYearMark['mark'];

/**
The words a screen reader says for a cell.
*/
export const markWords: Record<YearMarkKind, string> = {
  done: 'Done',
  missed: 'Missed',
  streak_ended: 'Streak ended',
  skipped: 'Skipped',
  away: 'Time away',
  not_yet: 'Not yet',
  before_start: 'Before the goal began',
};
