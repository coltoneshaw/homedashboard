import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { RollingGrid } from './RollingGrid';

const week = (first: string[]) =>
  first.map((date) => ({ date, day: Number(date.slice(8)), isToday: false }));

describe('RollingGrid', () => {
  it.each([
    ['2027-01-01', 'Jan'],
    ['2027-02-01', 'Feb'],
  ])('names the month over the 1st: %s', (date, name) => {
    renderUi(<RollingGrid weeks={[week(['2026-12-31', date, '2027-03-02'])]} events={[]} />);
    expect(screen.getByText(name)).toBeVisible();
  });

  it('names no month over any other day', () => {
    renderUi(<RollingGrid weeks={[week(['2026-12-30', '2026-12-31'])]} events={[]} />);
    expect(screen.queryByText('Dec')).toBeNull();
  });

  it('keeps the merged tag with the title', () => {
    renderUi(
      <RollingGrid
        weeks={[week(['2026-12-22'])]}
        events={[{ id: 'a', title: 'Soccer practice', date: '2026-12-22', tag: 'C H' }]}
      />,
    );
    expect(screen.getByText('Soccer practice')).toBeVisible();
    expect(screen.getByText('C H')).toBeVisible();
  });
});
