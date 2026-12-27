import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { addDays } from '@/lib/dates';
import { renderUi } from '@/test/renderUi';
import { goalYearMark } from '@/test/wireFixtures';
import { YearGrid, YearNumbers } from './YearGrid';
import type { YearCounts } from './YearGrid';
import type { YearMark, YearMarkKind } from './yearMarks';

const counts: YearCounts = { streak: 1, best: 2, done: 3, missed: 4, skippedOrAway: 5 };

function days(first: string, kinds: readonly YearMarkKind[]): YearMark[] {
  return kinds.map((mark, index) => {
    const day = addDays(first, index);
    return goalYearMark({ from: day, to: day, mark });
  });
}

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
    renderUi(<YearGrid marks={marks} counts={counts} />);
    const grid = screen.getByRole('img', { name: '3 done, 4 missed, 5 skipped or away' });
    expect(grid).toBeVisible();
    const seen = [...grid.querySelectorAll('[data-mark]')].map(
      (cell) => (cell as HTMLElement).dataset['mark'],
    );
    expect(seen).toEqual(marks.map((mark) => mark.mark));
    expect(grid.querySelector('[data-mark="done"]')).toHaveAttribute('title', 'Dec 14: Done');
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

describe('YearNumbers and the key', () => {
  it('says each number with its words', () => {
    renderUi(
      <YearNumbers counts={{ streak: 19, best: 45, done: 305, missed: 33, skippedOrAway: 21 }} />,
    );
    expect(screen.getByText('305')).toBeVisible();
    expect(screen.getByText('skipped or away')).toBeVisible();
    expect(screen.getByText('in a row now')).toBeVisible();
  });

  it('names the six looks, each once', () => {
    renderUi(<YearGrid marks={[]} counts={counts} />);
    for (const title of ['Done', 'In a row', 'Missed', 'Streak ended', 'Skipped', 'Time away']) {
      expect(screen.getByText(title)).toBeVisible();
    }
  });
});
