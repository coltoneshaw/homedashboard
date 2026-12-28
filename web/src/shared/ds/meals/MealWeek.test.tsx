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
  { date: '2026-12-21', weekday: 'Mon', dinner: { title: 'Sheet pan chicken and peppers' } },
  { date: '2026-12-22', weekday: 'Tue', dinner: { title: 'Slow cooker chili' } },
  { date: '2026-12-23', weekday: 'Wed', dinner: { title: 'Vegetable fried rice' } },
  { date: '2026-12-24', weekday: 'Thu', dinner: { title: 'Black bean tacos' } },
  { date: '2026-12-25', weekday: 'Fri', dinner: { title: 'Pizza night' } },
  { date: '2026-12-26', weekday: 'Sat', dinner: { title: 'Pulled pork' } },
  { date: '2026-12-27', weekday: 'Sun', dinner: { title: 'Chicken fajitas' } },
];

// A tile made short on purpose: whole rows or the line, never a row cut.
describe('MealWeek on a Sunday, one dinner left', () => {
  it.each([
    { name: 'no room: the line stands alone and counts one', room: 0, line: '1 dinner' },
    { name: 'room for the row: no line', room: 400, line: null },
  ])('with $name', ({ room, line }) => {
    fitLayout(room);
    renderUi(<MealWeek days={week.slice(-1)} onOpen={vi.fn()} />);
    if (line) {
      expect(screen.getByText(line)).toBeVisible();
      expect(screen.getByRole('button', { name: 'Show all 1 dinner' })).toBeVisible();
    } else expect(screen.queryByText(/^\d+ dinners?$/)).toBeNull();
  });
});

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
    const list = screen.getByRole('list', { name: 'Next dinners' });
    expect(within(list).queryAllByRole('listitem')).toHaveLength(rows);
    if (line) expect(screen.getByText(line)).toBeVisible();
    else expect(screen.queryByText(/more$|^\d+ dinners$/)).toBeNull();
  });
});

// The line says how many are left out; with a way to the rest it is a button.
describe('MealWeek, the line for the dinners left out', () => {
  const room = 2 * fitRow + fitGap + fitLine;

  it('says how many are left even where there is nowhere to go', () => {
    fitLayout(room);
    renderUi(<MealWeek days={week} />);
    expect(screen.getByText('+5 more')).toBeVisible();
    expect(screen.queryByRole('button', { name: /Show all/ })).toBeNull();
  });

  it('opens what holds the rest from the line', async () => {
    fitLayout(room);
    const onOpen = vi.fn();
    renderUi(<MealWeek days={week} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole('button', { name: 'Show all 7 dinners' }));
    expect(onOpen).toHaveBeenCalled();
  });
});
