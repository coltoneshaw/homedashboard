import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { SpendCalendar } from './SpendCalendar';

const days = (label: string) => [
  ...screen.getByRole('img', { name: label }).querySelectorAll('[data-day]'),
];

describe('SpendCalendar', () => {
  it('has every day of a month starting on a Sunday, in the seventh column', () => {
    // March 2026 starts on a Sunday and has 31 days.
    renderUi(<SpendCalendar month={'2026-03-10'} passedDays={0} levels={[]} label="March" />);
    const cells = [...screen.getByRole('img', { name: 'March' }).children];
    expect(days('March')).toHaveLength(31);
    expect(cells.findIndex((cell) => 'day' in (cell as HTMLElement).dataset)).toBe(6);
  });

  it('has every day of a month starting on a Monday, in the first column', () => {
    // June 2026 starts on a Monday and has 30 days.
    renderUi(<SpendCalendar month={'2026-06-01'} passedDays={0} levels={[]} label="June" />);
    const cells = [...screen.getByRole('img', { name: 'June' }).children];
    expect(days('June')).toHaveLength(30);
    expect(cells.findIndex((cell) => 'day' in (cell as HTMLElement).dataset)).toBe(0);
  });

  it('shades past days, dashes future days and rings today', () => {
    renderUi(
      <SpendCalendar
        month={'2026-06-01'}
        passedDays={3}
        today={3}
        levels={[0, 2, 4, 4]}
        label="June"
      />,
    );
    const [one, two, three, four] = days('June');
    expect(one).toHaveAttribute('data-level', '0');
    expect(two).toHaveAttribute('data-level', '2');
    expect(three).toHaveAttribute('data-level', '4');
    expect(three).toHaveAttribute('data-today');
    expect(four).toHaveAttribute('data-state', 'future');
    expect(four).not.toHaveAttribute('data-level');
    expect(one).not.toHaveAttribute('data-today');
  });

  it('shows the legend words', () => {
    renderUi(<SpendCalendar month={'2026-06-01'} passedDays={1} levels={[]} label="June" />);
    expect(screen.getByText('Less')).toBeVisible();
    expect(screen.getByText('More')).toBeVisible();
  });
});
