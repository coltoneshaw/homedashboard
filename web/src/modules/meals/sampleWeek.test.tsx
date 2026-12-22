import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { MealsPage } from './MealsPage';
import { mealWeekFor } from './mealsFixtures';
import { sheetMeal } from './sheetMeal';
import { resetStock } from './stockStore';

// The clock is set a little after noon in the household's zone (Chicago).
const days = [
  { name: 'a Monday', today: '2026-12-14', at: '2026-12-14T19:00:00Z', title: 'December 14 to 20' },
  { name: 'a Sunday', today: '2026-12-20', at: '2026-12-20T19:00:00Z', title: 'December 14 to 20' },
  {
    name: 'a Wednesday',
    today: '2026-12-30',
    at: '2026-12-30T19:00:00Z',
    title: 'December 28 to January 3',
  },
  {
    name: 'a Tuesday in January',
    today: '2027-01-05',
    at: '2027-01-05T19:00:00Z',
    title: 'January 4 to 10',
  },
];

describe('the sample dinners follow the clock', () => {
  beforeEach(() => {
    resetStock();
  });

  it.each(days)('$name: tonight is the dinner the week gives for today', ({ today }) => {
    const week = mealWeekFor(today);
    expect(week).toHaveLength(7);
    expect(week.filter((slot) => slot.isToday)).toHaveLength(1);
    const tonight = week.find((slot) => slot.isToday);
    const listed = tonight && 'meal' in tonight ? tonight.meal.title : undefined;
    expect(sheetMeal(today, today, {})?.title).toBe(listed);
    expect((week[0]?.date ?? '9') <= today && today <= (week[6]?.date ?? '')).toBe(true);
  });

  it.each(days)('$name: the Meals page is titled for its week', async ({ at, title }) => {
    stubApi({ 'GET /session': () => session({ serverTime: at }) });
    renderUi(<MealsPage />, { route: '/meals' });
    expect(await screen.findByRole('heading', { name: `Meals · ${title}` })).toBeVisible();
    expect(screen.getByText('This is sample content')).toBeVisible();
  });
});
