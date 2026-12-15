import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DaySchedule } from '../calendar/DaySchedule';
import { MealWeek } from './MealWeek';

describe('MealWeek', () => {
  it('lists dinners, counts what is unplanned and opens planning', async () => {
    const onPlan = vi.fn();
    renderUi(
      <MealWeek
        days={[
          {
            date: '2026-12-14',
            weekday: 'Mon',
            isToday: true,
            dinner: { title: 'Chicken fajitas' },
          },
          {
            date: '2026-12-15',
            weekday: 'Tue',
            dinner: { title: 'Pulled pork' },
          },
          { date: '2026-12-16', weekday: 'Wed' },
        ]}
        onPlan={onPlan}
      />,
    );
    expect(screen.getByText('Chicken fajitas')).toBeVisible();
    expect(screen.getByText('Pulled pork')).toBeVisible();
    expect(screen.getByText('Not planned yet')).toBeVisible();
    expect(screen.getByText('1 to plan')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Plan meals' }));
    expect(onPlan).toHaveBeenCalled();
  });
});

describe('DaySchedule', () => {
  it('gives each person a column with their events', () => {
    renderUi(
      <DaySchedule
        date="2026-12-14"
        people={[
          {
            id: 1,
            name: 'Philip',
            color: 'grape',
            events: [{ id: 'bjj', title: 'BJJ', start: 1020, end: 1050 }],
          },
          { id: 2, name: 'Winston', color: 'pink', events: [] },
        ]}
        fromHour={7}
        toHour={21}
        now={605}
      />,
    );
    expect(screen.getByRole('heading', { name: 'Philip' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Winston' })).toBeVisible();
    expect(screen.getByText('BJJ 5:00')).toBeVisible();
  });
});
