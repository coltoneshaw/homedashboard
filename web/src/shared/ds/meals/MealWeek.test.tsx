import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { fitGap, fitLine, fitRow, fitLayout } from '@/test/fitLayout';
import { renderUi } from '@/test/renderUi';
import { DaySchedule } from '../calendar/DaySchedule';
import { MealWeek } from './MealWeek';

describe('MealWeek', () => {
  it('lists dinners and opens planning', async () => {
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
    expect(screen.getByText('Not planned')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Plan meals' }));
    expect(onPlan).toHaveBeenCalled();
  });
});

describe('MealWeek, a day pressed', () => {
  it.each([
    {
      name: 'a planned day says what is on screen, then what a tap does',
      dinner: { title: 'Pulled pork' },
      press: /^Tue Pulled pork Change the dinner$/,
    },
    {
      name: 'a free day says so, then what a tap does',
      dinner: undefined,
      press: /^Tue Not planned Plan a dinner$/,
    },
  ])('$name', async ({ dinner, press }) => {
    const onPlanDay = vi.fn();
    renderUi(
      <MealWeek
        days={[{ date: '2026-12-15', weekday: 'Tue', canChange: true, ...(dinner && { dinner }) }]}
        onPlanDay={onPlanDay}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: press }));
    expect(onPlanDay).toHaveBeenCalledWith('2026-12-15');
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
            name: 'Fi',
            color: 'grape',
            events: [{ id: 'bjj', title: 'BJJ', start: 1020, end: 1050 }],
          },
          { id: 2, name: 'Wren', color: 'pink', events: [] },
        ]}
        fromHour={7}
        toHour={21}
        now={605}
      />,
    );
    expect(screen.getByRole('heading', { name: 'Fi' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Wren' })).toBeVisible();
    expect(screen.getByText('BJJ 5:00')).toBeVisible();
  });
});

const week = [
  ['2026-12-21', 'Mon', 'Sheet pan chicken and peppers'],
  ['2026-12-22', 'Tue', 'Slow cooker chili'],
  ['2026-12-23', 'Wed', 'Vegetable fried rice'],
  ['2026-12-24', 'Thu', 'Black bean tacos'],
  ['2026-12-25', 'Fri', 'Pizza night'],
  ['2026-12-26', 'Sat', 'Pulled pork'],
  ['2026-12-27', 'Sun', 'Chicken fajitas'],
].map(([date, weekday, title]) => ({
  date: date ?? '',
  weekday: weekday ?? '',
  dinner: { title: title ?? '' },
}));

// A tile made short on purpose: whole rows or the line, never a row cut.
describe('MealWeek in a tile with little room', () => {
  it.each([
    {
      name: 'room for two rows and the line',
      room: 2 * fitRow + fitGap + fitLine,
      rows: 2,
      line: '+5 more',
    },
    { name: 'less than a row and the line', room: fitRow, rows: 0, line: '7 dinners' },
    { name: 'no room', room: 0, rows: 0, line: '7 dinners' },
    { name: 'room for the whole week', room: 400, rows: 7, line: null },
  ])('with $name shows $rows rows', ({ room, rows, line }) => {
    fitLayout(room);
    renderUi(<MealWeek days={week} onOpen={vi.fn()} />);
    const list = screen.getByRole('list', { name: 'Dinners this week' });
    expect(within(list).queryAllByRole('listitem')).toHaveLength(rows);
    if (line) expect(screen.getByText(line)).toBeVisible();
    else expect(screen.queryByText(/more$|dinners$/)).toBeNull();
  });
});
