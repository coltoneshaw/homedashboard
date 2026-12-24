import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { addDays } from '@/lib/dates';
import { renderUi } from '@/test/renderUi';
import { goalYearMark } from '@/test/wireFixtures';
import { YearGrid, YearLegend, YearNumbers } from './YearGrid';
import type { YearCounts } from './YearGrid';
import { placeMarks } from './yearMarks';
import type { YearMark, YearMarkKind } from './yearMarks';

const counts: YearCounts = { streak: 1, best: 2, done: 3, missed: 4, skippedOrAway: 5 };

function days(first: string, kinds: readonly YearMarkKind[]): YearMark[] {
  return kinds.map((mark, index) => {
    const day = addDays(first, index);
    return goalYearMark({ from: day, to: day, mark });
  });
}

function windows(first: string, length: number, count: number): YearMark[] {
  return Array.from({ length: count }, (_, index) => ({
    from: addDays(first, index * length),
    to: addDays(first, index * length + length - 1),
    mark: 'done' as const,
    inStreak: false,
    isToday: false,
  }));
}

describe('placeMarks', () => {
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
    const placed = placeMarks(marks);
    expect(placed.rows).toBe(rows);
    expect(placed.weeks).toBe(weeks);
    const end = placed.cells.at(-1);
    expect(end && [end.column, end.row]).toEqual(last);
  });

  it('names a month over the first column it begins, and leaves out one with no room', () => {
    const placed = placeMarks(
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

describe('YearGrid', () => {
  it('draws a cell for each mark, in the word the server gave', () => {
    const marks = days('2026-12-14', [
      'done',
      'missed',
      'streak_ended',
      'skipped',
      'away',
      'not_yet',
      'before_start',
    ]);
    const { container } = renderUi(<YearGrid marks={marks} counts={counts} />);
    expect(screen.getByRole('img', { name: '3 done, 4 missed, 5 skipped or away' })).toBeVisible();
    const seen = [...container.querySelectorAll('[data-mark]')].map(
      (cell) => (cell as HTMLElement).dataset['mark'],
    );
    expect(seen).toEqual(marks.map((mark) => mark.mark));
    expect(container.querySelector('[data-mark="done"]')).toHaveAttribute('title', 'Dec 14: Done');
  });

  it('marks today and the streak running now', () => {
    const marks: YearMark[] = [
      { from: '2026-12-21', to: '2026-12-21', mark: 'done', inStreak: true, isToday: true },
    ];
    const { container } = renderUi(<YearGrid marks={marks} counts={counts} />);
    const cell = container.querySelector('[data-mark="done"]');
    expect(cell).toHaveAttribute('data-streak', 'true');
    expect(cell).toHaveAttribute('data-today', 'true');
  });
});

describe('YearNumbers and YearLegend', () => {
  it('says each number with its words', () => {
    renderUi(
      <YearNumbers counts={{ streak: 19, best: 45, done: 305, missed: 33, skippedOrAway: 21 }} />,
    );
    expect(screen.getByText('305')).toBeVisible();
    expect(screen.getByText('skipped or away')).toBeVisible();
    expect(screen.getByText('in a row now')).toBeVisible();
  });

  it('names the six looks, each once', () => {
    renderUi(<YearLegend />);
    for (const title of ['Done', 'In a row', 'Missed', 'Streak ended', 'Skipped', 'Time away']) {
      expect(screen.getByText(title)).toBeVisible();
    }
  });
});
