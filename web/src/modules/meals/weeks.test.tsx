import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { MealPlanCopy } from '@/lib/wire';
import { planStub } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { mealPlanDay } from '@/test/wireFixtures';
import { mealsModule } from './module';

// The screen's today is Monday 14 December 2026.
function show(at: string, who: 'parent' | 'kid' = 'parent') {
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
      'GET /meals/plan': planStub({}),
      'POST /meals/plan/copy': () => copied,
    },
  });
}

const step = (name: 'Last week' | 'Next week') => screen.getByRole('button', { name });
const heading = (name: string) => screen.getByRole('heading', { name });
const thisWeek = () => screen.queryByRole('button', { name: 'This week' });

/**
Waits for the page's row of seven days to show this week: its first and its last
day, as a reader reads them ("Mon, Dec 21").
*/
async function expectWeek([first, last]: readonly [string, string]) {
  await waitFor(() => {
    const days = within(screen.getByRole('list', { name: "The week's dinners" })).getAllByRole(
      'listitem',
    );
    expect(days).toHaveLength(7);
    expect(days[0]).toHaveTextContent(first);
    expect(days[6]).toHaveTextContent(last);
  });
}

const THIS_WEEK = ['Mon, Dec 14', 'Sun, Dec 20'] as const;
const NEXT_WEEK = ['Mon, Dec 21', 'Sun, Dec 27'] as const;
const YEAR_END = ['Mon, Dec 28', 'Sun, Jan 3'] as const;
const NEW_YEAR = ['Mon, Jan 4', 'Sun, Jan 10'] as const;
const CLOCKS_FORWARD = ['Mon, Mar 8', 'Sun, Mar 14'] as const;

describe('stepping to another week', () => {
  it.each([
    { name: 'this week', at: '/meals', from: THIS_WEEK },
    { name: 'a Monday in the address', at: '/meals?week=2026-12-21', from: NEXT_WEEK },
    { name: 'a day in the middle of a week', at: '/meals?week=2026-12-23', from: NEXT_WEEK },
    { name: 'a Sunday', at: '/meals?week=2026-12-27', from: NEXT_WEEK },
    { name: 'something that is not a day', at: '/meals?week=nonsense', from: THIS_WEEK },
    { name: 'a day that does not exist', at: '/meals?week=2026-13-45', from: THIS_WEEK },
    { name: 'the week the year ends in', at: '/meals?week=2026-12-31', from: YEAR_END },
    { name: 'a week in the new year', at: '/meals?week=2027-01-06', from: NEW_YEAR },
    {
      name: 'the week the clocks go forward',
      at: '/meals?week=2027-03-14',
      from: CLOCKS_FORWARD,
    },
  ])('reads $name', async ({ at, from }) => {
    show(at);
    await expectWeek(from);
  });

  it('steps back and forth and offers This week only away from it', async () => {
    show('/meals');
    await expectWeek(THIS_WEEK);
    expect(heading('This week')).toBeVisible();
    expect(thisWeek()).toBeNull();
    await userEvent.click(step('Next week'));
    await expectWeek(NEXT_WEEK);
    expect(heading('Next week · Dec 21 to 27')).toBeVisible();
    expect(thisWeek()).toBeVisible();
    await userEvent.click(step('Last week'));
    await userEvent.click(step('Last week'));
    await expectWeek(['Mon, Dec 7', 'Sun, Dec 13']);
    expect(heading('Last week · Dec 7 to 13')).toBeVisible();
    await userEvent.click(step('Last week'));
    await expectWeek(['Mon, Nov 30', 'Sun, Dec 6']);
    expect(heading('Nov 30 to Dec 6')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'This week' }));
    await expectWeek(THIS_WEEK);
    expect(heading('This week')).toBeVisible();
    expect(thisWeek()).toBeNull();
  });

  it('steps over the year end, forward and back', async () => {
    show('/meals?week=2026-12-28');
    await expectWeek(YEAR_END);
    expect(heading('Dec 28 to Jan 3')).toBeVisible();
    await userEvent.click(step('Next week'));
    await expectWeek(NEW_YEAR);
    expect(heading('Jan 4 to 10')).toBeVisible();
    await userEvent.click(step('Last week'));
    await expectWeek(YEAR_END);
    await userEvent.click(step('Last week'));
    await expectWeek(NEXT_WEEK);
  });

  it('lets a kid step weeks, with no copy button', async () => {
    show('/meals', 'kid');
    await userEvent.click(await screen.findByRole('button', { name: 'Next week' }));
    await expectWeek(NEXT_WEEK);
    expect(screen.queryByRole('button', { name: 'Copy to next week' })).toBeNull();
  });

  it('copies the shown week, and See next week shows the week after it', async () => {
    show('/meals');
    await userEvent.click(await screen.findByRole('button', { name: 'Copy to next week' }));
    const dialog = await screen.findByRole('dialog', { name: 'Next week' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'See next week' }));
    await expectWeek(NEXT_WEEK);
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Next week' })).toBeNull();
    });
    expect(thisWeek()).toBeVisible();
  });
});
