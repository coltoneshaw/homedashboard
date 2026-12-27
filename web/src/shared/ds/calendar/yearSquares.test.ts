import { describe, expect, it } from 'vitest';
import { addDays } from '@/lib/dates';
import { placeSquares } from './yearSquares';
import type { YearSquare, YearSquareKind } from './yearSquares';

function days(first: string, kinds: readonly YearSquareKind[]): YearSquare[] {
  return kinds.map((mark, index) => {
    const day = addDays(first, index);
    return { from: day, to: day, mark, inStreak: false, isToday: false };
  });
}

function windows(first: string, length: number, count: number): YearSquare[] {
  return Array.from({ length: count }, (_, index) => ({
    from: addDays(first, index * length),
    to: addDays(first, index * length + length - 1),
    mark: 'done' as const,
    inStreak: false,
    isToday: false,
  }));
}

describe('placeSquares', () => {
  it.each([
    {
      name: 'a daily goal fills a week a column',
      marks: days(
        '2026-01-05',
        Array.from({ length: 15 }, () => 'done' as const),
      ),
      rows: 7,
      weeks: 3,
      last: [3, 1],
    },
    {
      name: 'a weekly goal is one row',
      marks: windows('2026-01-05', 7, 10),
      rows: 1,
      weeks: 10,
      last: [10, 1],
    },
    { name: 'nothing is nothing', marks: [], rows: 0, weeks: 0, last: undefined },
  ])('$name', ({ marks, rows, weeks, last }) => {
    const placed = placeSquares(marks);
    expect(placed.rows).toBe(rows);
    expect(placed.weeks).toBe(weeks);
    const end = placed.cells.at(-1);
    expect(end && [end.column, end.row]).toEqual(last);
  });

  it('names a month over the first column it begins, and leaves out one with no room', () => {
    const placed = placeSquares(
      days(
        '2026-01-26',
        Array.from({ length: 49 }, () => 'done' as const),
      ),
    );
    // January lasts a week here: no room for its name before February begins.
    expect(placed.months).toEqual([
      { name: 'February', column: 2 },
      { name: 'March', column: 6 },
    ]);
  });
});
