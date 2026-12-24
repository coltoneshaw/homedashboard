import { monthName } from '@/lib/dates';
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
A mark placed on the grid.
*/
export interface PlacedMark {
  mark: YearMark;
  column: number;
  row: number;
}

/**
A month's name over the week its first window falls in.
*/
export interface MonthLabel {
  name: string;
  column: number;
}

const DAYS_IN_A_WEEK = 7;

/**
Lays the marks out in the order the server sent them: a daily goal fills a week a
column, seven down, and any other goal one window a column in one row. The week
the first mark starts is the server's: nothing here works out a weekday. A month
is named over the first column whose first mark falls in it.
*/
export function placeMarks(marks: readonly YearMark[]): {
  cells: PlacedMark[];
  months: MonthLabel[];
  rows: number;
  weeks: number;
} {
  const first = marks[0];
  if (!first) return { cells: [], months: [], rows: 0, weeks: 0 };
  const rows = first.from === first.to ? DAYS_IN_A_WEEK : 1;
  const cells = marks.map((mark, index) => ({
    mark,
    column: Math.floor(index / rows) + 1,
    row: (index % rows) + 1,
  }));
  const months: MonthLabel[] = [];
  let last = '';
  for (const { mark, column, row } of cells) {
    if (row !== 1) continue;
    const name = monthName(mark.to);
    if (name !== last) months.push({ name, column });
    last = name;
  }
  // A month that gives way to the next within two weeks has no room for its name.
  const named = months.filter((month, index) => {
    const next = months[index + 1];
    return next === undefined || next.column - month.column >= 3;
  });
  return { cells, months: named, rows, weeks: Math.ceil(marks.length / rows) };
}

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
