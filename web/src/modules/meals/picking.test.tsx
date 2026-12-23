import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { freeDay, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { mealPlan, mealRecipeList, mealRecipeSummary, mealUnplannedDay } from '@/test/wireFixtures';
import { addDays } from '@/lib/dates';
import type { MealPlanDay } from '@/lib/wire';
import { mealsModule } from './module';

// The default clock is Monday, December 14, 2026. Alex's PIN is 4821.
const TODAY = '2026-12-14';

/**
A server that keeps the plan: Monday is Pasta bake, the rest are not planned. A
write needs a parent's PIN unless `needsPin` is false, and a wrong PIN is refused.
*/
function planServer({ needsPin = false }: { needsPin?: boolean } = {}) {
  const plan = new Map<string, MealPlanDay>([
    [TODAY, { ...recipeDay({ title: 'Pasta bake' }), date: TODAY }],
  ]);
  const writes: string[] = [];
  const pinOk = (headers: Headers): Response | undefined => {
    if (!needsPin) return undefined;
    const pin = headers.get('X-Parent-Pin');
    if (pin === null) return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
    if (pin !== '4821') return refuse(401, 'Wrong PIN. 3 tries left.');
    return undefined;
  };
  const api: Stubs = {
    'GET /meals/plan': ({ query }) =>
      mealPlan({
        days: Array.from({ length: 7 }, (_, offset) => {
          const date = addDays(query.get('from') ?? TODAY, offset);
          return plan.get(date) ?? mealUnplannedDay(date);
        }),
      }),
    'GET /meals/recipes': () =>
      mealRecipeList({
        recipes: [
          mealRecipeSummary({ id: 1, title: 'Pasta bake' }),
          mealRecipeSummary({ id: 2, title: 'Chicken fajitas', prepMin: 10, cookMin: 20 }),
        ],
      }),
    'PUT /meals/plan/{date}': ({ path, body, headers }) => {
      const refused = pinOk(headers);
      if (refused) return refused;
      const date = path['date'] ?? '';
      const day: MealPlanDay = body.recipeId
        ? {
            ...recipeDay({ recipeId: body.recipeId, title: 'Chicken fajitas' }),
            date,
          }
        : { ...freeDay(body.title ?? ''), date };
      plan.set(date, day);
      writes.push(`PUT ${date} ${JSON.stringify(body)}`);
      return day;
    },
    'DELETE /meals/plan/{date}': ({ path, headers }) => {
      const refused = pinOk(headers);
      if (refused) return refused;
      plan.delete(path['date'] ?? '');
      writes.push(`DELETE ${path['date'] ?? ''}`);
      return undefined;
    },
  };
  return { api, writes };
}

async function pickFirstDay() {
  const buttons = await screen.findAllByRole('button', { name: 'Pick a dinner' });
  await userEvent.click(buttons.at(0) ?? buttons[0] ?? document.body);
}

async function tap(pad: HTMLElement, pin: string) {
  for (const digit of pin) {
    await userEvent.click(within(pad).getByRole('button', { name: digit }));
  }
}

describe('planning a dinner on the Meals page', () => {
  it.each([
    {
      name: 'a recipe',
      act: async (picker: HTMLElement) => {
        await userEvent.click(within(picker).getByRole('button', { name: /Chicken fajitas/ }));
      },
      write: 'PUT 2026-12-15 {"recipeId":2}',
      shown: 'Chicken fajitas',
    },
    {
      name: 'a title of its own',
      act: async (picker: HTMLElement) => {
        await userEvent.type(
          within(picker).getByRole('textbox', { name: 'Something else' }),
          'Leftovers',
        );
        await userEvent.click(within(picker).getByRole('button', { name: 'Set' }));
      },
      write: 'PUT 2026-12-15 {"title":"Leftovers"}',
      shown: 'Leftovers',
    },
  ])('a parent sets a day with $name', async ({ act, write, shown }) => {
    const { api, writes } = planServer();
    renderModule(mealsModule, { at: '/meals', api, who: 'parent' });
    await pickFirstDay();
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Tuesday' });
    expect(within(picker).getByText('45 minutes')).toBeVisible();
    await act(picker);
    expect(await screen.findByRole('heading', { name: shown })).toBeVisible();
    expect(writes).toEqual([write]);
    expect(screen.queryByRole('dialog', { name: /Pick a dinner/ })).toBeNull();
  });

  it('a parent changes a day and takes it off the plan', async () => {
    const { api, writes } = planServer();
    renderModule(mealsModule, { at: '/meals', api, who: 'parent' });
    await userEvent.click(await screen.findByRole('button', { name: 'Change' }));
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for tonight' });
    expect(within(picker).getByText('Pasta bake', { selector: 'b' })).toBeVisible();
    await userEvent.click(within(picker).getByRole('button', { name: 'Take it off the plan' }));
    await waitFor(() => {
      expect(screen.queryByRole('heading', { name: 'Pasta bake' })).toBeNull();
    });
    expect(writes).toEqual([`DELETE ${TODAY}`]);
  });

  it('shows what the server said when it refuses, and keeps the picker open', async () => {
    const { api } = planServer();
    renderModule(mealsModule, {
      at: '/meals',
      who: 'parent',
      api: { ...api, 'PUT /meals/plan/{date}': () => refuse(422, 'That dinner is gone.') },
    });
    await pickFirstDay();
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Tuesday' });
    await userEvent.click(within(picker).getByRole('button', { name: /Chicken fajitas/ }));
    expect(await within(picker).findByText('That dinner is gone.')).toBeVisible();
  });

  it('a bare wall asks for a parent PIN, then sends the change again with it', async () => {
    const { api, writes } = planServer({ needsPin: true });
    renderModule(mealsModule, { at: '/meals', api, who: 'wall' });
    await pickFirstDay();
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Tuesday' });
    await userEvent.click(within(picker).getByRole('button', { name: /Chicken fajitas/ }));
    const pad = await screen.findByRole('dialog', { name: "Parent's PIN" });
    await tap(pad, '4821');
    expect(await screen.findByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(writes).toEqual(['PUT 2026-12-15 {"recipeId":2}']);
  });

  it('a signed-in kid sees no way to set or clear a day', async () => {
    const { api } = planServer();
    renderModule(mealsModule, { at: '/meals', api, who: 'kid' });
    expect(await screen.findByRole('heading', { name: 'Pasta bake' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Pick a dinner' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Change' })).toBeNull();
  });
});
