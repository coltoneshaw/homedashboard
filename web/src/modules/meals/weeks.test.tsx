import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { MealPlanCopy } from '@/lib/wire';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { mealPlanDay } from '@/test/wireFixtures';
import { mealsModule } from './module';

// The screen's today is Monday 14 December.
function show(at: string, who: 'parent' | 'kid' = 'parent') {
  const asked: string[] = [];
  const copied: MealPlanCopy = {
    days: ['21', '22', '23', '24', '25', '26', '27'].map((day) =>
      mealPlanDay({ date: `2026-12-${day}` }),
    ),
    copiedDays: ['2026-12-21'],
  };
  renderModule(mealsModule, {
    at,
    who,
    api: {
      'GET /meals/plan': (request) => {
        asked.push(request.query.get('from') ?? '');
        return planStub({ 0: recipeDay() })(request);
      },
      'POST /meals/plan/copy': () => copied,
    },
  });
  return asked;
}

const step = (name: 'Last week' | 'Next week') => screen.getByRole('button', { name });
const thisWeek = () => screen.queryByRole('button', { name: 'This week' });

const lastAsked = (asked: string[], from: string) =>
  waitFor(() => {
    expect(asked.at(-1)).toBe(from);
  });

describe('stepping to another week', () => {
  it('steps back and forth and offers This week only away from it', async () => {
    const asked = show('/meals');
    await screen.findByRole('button', { name: 'Next week' });
    await lastAsked(asked, '2026-12-14');
    expect(thisWeek()).toBeNull();
    await userEvent.click(step('Next week'));
    await lastAsked(asked, '2026-12-21');
    expect(thisWeek()).toBeVisible();
    await userEvent.click(step('Last week'));
    await userEvent.click(step('Last week'));
    await lastAsked(asked, '2026-12-07');
    await userEvent.click(screen.getByRole('button', { name: 'This week' }));
    await lastAsked(asked, '2026-12-14');
    expect(thisWeek()).toBeNull();
  });

  it.each([
    { name: 'a Monday in the address', at: '/meals?week=2026-12-21', from: '2026-12-21' },
    { name: 'a day in the middle of a week', at: '/meals?week=2026-12-23', from: '2026-12-21' },
    { name: 'something that is not a day', at: '/meals?week=nonsense', from: '2026-12-14' },
    { name: 'a day that does not exist', at: '/meals?week=2026-13-45', from: '2026-12-14' },
  ])('reads $name', async ({ at, from }) => {
    const asked = show(at);
    await lastAsked(asked, from);
    // Tonight, on the real week, is read too; the page's own cards are the week asked for.
    expect(asked).toContain(from);
  });

  it('lets a kid step weeks, with no copy button', async () => {
    const asked = show('/meals', 'kid');
    await userEvent.click(await screen.findByRole('button', { name: 'Next week' }));
    await lastAsked(asked, '2026-12-21');
    expect(screen.queryByRole('button', { name: 'Copy to next week' })).toBeNull();
  });

  it('copies the shown week to the one after it, and See next week shows it', async () => {
    const asked = show('/meals');
    await userEvent.click(await screen.findByRole('button', { name: 'Copy to next week' }));
    const dialog = await screen.findByRole('dialog', { name: 'Next week' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'See next week' }));
    await lastAsked(asked, '2026-12-21');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Next week' })).toBeNull();
    });
    expect(thisWeek()).toBeVisible();
  });
});
