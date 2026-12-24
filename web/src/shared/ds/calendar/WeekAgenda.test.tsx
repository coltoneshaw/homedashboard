import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WeekAgenda } from './WeekAgenda';

const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'].map((weekday, index) => ({
  date: `2026-12-${String(14 + index)}`,
  weekday,
  label: `Dec ${String(14 + index)}`,
  isToday: index === 0,
  lines: index === 1 ? [{ id: 'a', text: 'Appointment', colors: [], time: '10:00' }] : [],
}));

const month = {
  month: '2026-12-14',
  today: '2026-12-14',
  week: { from: '2026-12-14', to: '2026-12-20' },
  marked: [],
  onStep: () => undefined,
};

function week(dates: Parameters<typeof WeekAgenda>[0]['dates']) {
  renderUi(<WeekAgenda month={month} dates={dates} days={days} />);
}

describe('the opened week', () => {
  it('writes each day with its events whole', () => {
    week([]);
    expect(screen.getByText('Appointment')).toBeVisible();
    expect(screen.getByText('10:00')).toBeVisible();
    for (const { weekday } of days)
      expect(screen.getByRole('heading', { name: weekday })).toBeVisible();
  });

  it.each([
    { dates: [], says: 'Nothing this month' },
    {
      dates: [
        { id: 'd', text: 'Conference', colors: [], label: 'Thu, Dec 24', kind: 'allDay' as const },
      ],
      says: 'Conference',
    },
  ])('has its Dates panel say $says', ({ dates, says }) => {
    week(dates);
    expect(screen.getByText(says)).toBeVisible();
  });
});
