import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DaySquares } from './DaySquares';

const cellsOf = (label: string) => [
  ...(screen.getByRole('img', { name: label }).children as HTMLCollectionOf<HTMLElement>),
];
const days = (label: string) => cellsOf(label).filter((cell) => 'day' in cell.dataset);

describe('DaySquares', () => {
  // March 2026 starts on a Sunday and has 31 days; June 2026 on a Monday with 30.
  it.each([
    { month: '2026-03-10', count: 31, firstColumn: 6 },
    { month: '2026-06-01', count: 30, firstColumn: 0 },
  ])('has every day of $month from column $firstColumn', ({ month, count, firstColumn }) => {
    renderUi(<DaySquares month={month} passedDays={0} levels={[]} label="Month" />);
    expect(days('Month')).toHaveLength(count);
    expect(cellsOf('Month').findIndex((cell) => 'day' in cell.dataset)).toBe(firstColumn);
  });

  it.each([
    { from: 8, across: false, drawn: [8, 9, 10, 11, 12, 13, 14] },
    { from: -2, across: false, drawn: [1, 2, 3, 4] },
    { from: 27, across: false, drawn: [27, 28, 29, 30] },
    { from: -2, across: true, drawn: [29, 30, 31, 1, 2, 3, 4] },
    { from: 27, across: true, drawn: [27, 28, 29, 30, 1, 2, 3] },
  ])(
    'draws seven cells for the week from $from, across months $across',
    ({ from, across, drawn }) => {
      renderUi(
        <DaySquares
          span="week"
          from={from}
          isAcrossMonths={across}
          month="2026-06-01"
          passedDays={0}
          levels={[]}
          label="Week"
        />,
      );
      expect(cellsOf('Week')).toHaveLength(7);
      expect(days('Week').map((cell) => Number(cell.dataset['day']))).toEqual(drawn);
    },
  );

  it("shades the days of the month before by the week's own levels", () => {
    renderUi(
      <DaySquares
        span="week"
        from={-2}
        isAcrossMonths
        month="2026-06-01"
        passedDays={1}
        today={1}
        levels={[3, 0, 1, 2]}
        label="Week"
      />,
    );
    const levels = days('Week').map((cell) => cell.dataset['level']);
    expect(levels).toEqual(['3', '0', '1', '2', undefined, undefined, undefined]);
  });

  it("reads the week's levels from its first day", () => {
    renderUi(
      <DaySquares
        span="week"
        from={-2}
        month="2026-06-01"
        passedDays={2}
        today={2}
        levels={[0, 0, 0, 4, 1]}
        label="Week"
      />,
    );
    expect(days('Week').map((cell) => cell.dataset['level'])).toEqual([
      '4',
      '1',
      undefined,
      undefined,
    ]);
  });

  it('shades past days, marks days to come and rings today', () => {
    renderUi(
      <DaySquares month="2026-06-01" passedDays={3} today={3} levels={[0, 2, 9, 4]} label="June" />,
    );
    const [one, two, three, four] = days('June');
    expect(one).toHaveAttribute('data-level', '0');
    expect(two).toHaveAttribute('data-level', '2');
    expect(three).toHaveAttribute('data-level', '4');
    expect(three).toHaveAttribute('data-today');
    expect(four).toHaveAttribute('data-later');
    expect(four).not.toHaveAttribute('data-level');
    expect(one).not.toHaveAttribute('data-today');
  });

  it.each([
    { legend: undefined, shown: false },
    { legend: { less: 'Less', more: 'More' }, shown: true },
  ])('has the legend words only when asked: $shown', ({ legend, shown }) => {
    renderUi(
      <DaySquares
        month="2026-06-01"
        passedDays={1}
        levels={[]}
        label="June"
        {...(legend ? { legend } : {})}
      />,
    );
    expect(screen.queryByText('Less') !== null).toBe(shown);
    expect(screen.queryByText('More') !== null).toBe(shown);
  });
});
