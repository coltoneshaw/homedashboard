import { monthName } from '@/lib/dates';
import type { Day } from '@/lib/dates';

/**
What a window of the year was: each has its own look.
*/
export type YearSquareKind =
  | 'done'
  | 'missed'
  | 'streak_ended'
  | 'skipped'
  | 'away'
  | 'not_yet'
  | 'before_start';

/**
One square of the year: a day, or a window when the squares are not daily.
*/
export interface YearSquare {
  from: Day;
  to: Day;
  mark: YearSquareKind;
  inStreak: boolean;
  isToday: boolean;
}

/**
A square placed on the grid.
*/
export interface PlacedSquare {
  mark: YearSquare;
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
Lays the squares out in the order given: daily squares fill a week a column,
seven down, and any other window one a column in one row. The week the first
square starts is the caller's: nothing here works out a weekday. A month is
named over the first column whose first square falls in it.
*/
export function placeSquares(marks: readonly YearSquare[]): {
  cells: PlacedSquare[];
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
