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
import { BoardPage, defineModule } from '@/shared/board';
import { mealsModule } from './module';

// The default clock is Monday, December 14, 2026. Alex's PIN is 4821.
const TODAY = '2026-12-14';

/**
A server that keeps the plan: Monday is Pasta bake, the rest are not planned. A
write needs a parent's PIN unless `needsPin` is false, and a wrong PIN is refused.
*/
function planServer({
  needsPin = false,
  recipes,
}: { needsPin?: boolean; recipes?: ReturnType<typeof mealRecipeList> | Response } = {}) {
  const plan = new Map<string, MealPlanDay>([
    [TODAY, { ...recipeDay({ title: 'Pasta bake' }), date: TODAY }],
    [addDays(TODAY, 2), { ...freeDay('Leftovers'), date: addDays(TODAY, 2) }],
  ]);
  const writes: string[] = [];
  // The PIN each write carried, null for none, including the ones refused.
  const pins: (string | null)[] = [];
  const pinOk = (headers: Headers): Response | undefined => {
    if (!needsPin) return undefined;
    const pin = headers.get('X-Parent-Pin');
    pins.push(pin);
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
      recipes ??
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
  return { api, writes, pins };
}

async function pickFirstDay() {
  const buttons = await screen.findAllByRole('button', { name: 'Pick a dinner' });
  await userEvent.click(buttons.at(0) ?? buttons[0] ?? document.body);
}

async function tap(pad: HTMLElement, pin: string) {
  for (const digit of pin) {
    await userEvent.click(within(pad).getByRole('button', { name: digit }));
  }
  await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
}

const fajitas = 'PUT 2026-12-15 {"recipeId":2}';

async function closePad(pad: HTMLElement) {
  // The pad's cross: Mantine draws it with no name of its own.
  const cross = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
  if (!cross) throw new Error('the pad has no cross');
  await userEvent.click(cross);
  await waitFor(() => {
    expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).toBeNull();
  });
}

async function chooseFajitas() {
  await pickFirstDay();
  const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Tuesday' });
  await userEvent.click(within(picker).getByRole('button', { name: /Chicken fajitas/ }));
  return picker;
}

describe('who can set a day, and what is sent', () => {
  it.each([
    { name: 'a parent', who: 'parent' as const, needsPin: false, steps: 'none', pins: [null] },
    {
      name: 'a bare wall, right PIN',
      who: 'wall' as const,
      needsPin: true,
      steps: '4821',
      pins: [null, '4821'],
    },
    {
      name: 'a bare wall, wrong PIN then the pad closed',
      who: 'wall' as const,
      needsPin: true,
      steps: '1111',
      pins: [null, '1111'],
    },
    {
      name: 'a bare wall, the pad closed',
      who: 'wall' as const,
      needsPin: true,
      steps: 'close',
      pins: [null],
    },
  ])('$name', async ({ who, needsPin, steps, pins }) => {
    const server = planServer({ needsPin });
    renderModule(mealsModule, { at: '/meals', api: server.api, who });
    const picker = await chooseFajitas();
    const isSet = steps === 'none' || steps === '4821';
    if (needsPin) {
      const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
      if (steps !== 'close') await tap(pad, steps);
      if (steps === '1111') {
        expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
      }
      if (!isSet) await closePad(pad);
    }
    if (isSet) {
      expect(await screen.findByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: /Pick a dinner/ })).toBeNull();
      });
      expect(server.writes).toEqual([fajitas]);
    } else {
      // Nothing was saved, the day is as it was and the picker waits, saying nothing: the pad was closed.
      expect(within(picker).queryByText('This needs a parent.')).toBeNull();
      expect(server.writes).toEqual([]);
      expect(screen.queryByRole('heading', { name: 'Chicken fajitas' })).toBeNull();
      expect(screen.getAllByText('Not planned yet').length).toBeGreaterThan(0);
    }
    expect(server.pins).toEqual(needsPin ? pins : []);
  });

  it('a signed-in kid sees no way to set or clear a day, and nothing is sent', async () => {
    const server = planServer();
    renderModule(mealsModule, { at: '/meals', api: server.api, who: 'kid' });
    expect(await screen.findByRole('heading', { name: 'Pasta bake' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Pick a dinner' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Change' })).toBeNull();
    expect(server.writes).toEqual([]);
  });
});

// A board with the dinner tile set to Saturday, December 19.
const saturdayHost = defineModule({
  id: 'sathost',
  name: 'Host',
  routes: [
    {
      path: '/sat',
      Component: () => (
        <BoardPage
          board="sat"
          title="Host"
          defaults={[
            {
              id: 'meals.tonight',
              widget: 'meals.tonight',
              size: '2x1',
              settings: { day: '2026-12-19' },
            },
          ]}
        />
      ),
    },
  ],
});

describe('Pick a dinner on a tile set to a day', () => {
  it('plans that day, not tonight', async () => {
    const server = planServer();
    renderModule(saturdayHost, {
      at: '/sat',
      beside: [mealsModule],
      api: server.api,
      who: 'parent',
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Pick a dinner' }));
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Saturday' });
    await userEvent.click(within(picker).getByRole('button', { name: /Chicken fajitas/ }));
    await waitFor(() => {
      expect(server.writes).toEqual(['PUT 2026-12-19 {"recipeId":2}']);
    });
  });
});

describe('planning a dinner on the Meals page', () => {
  it('sets a day with a title of its own', async () => {
    const server = planServer();
    renderModule(mealsModule, { at: '/meals', api: server.api, who: 'parent' });
    await pickFirstDay();
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Tuesday' });
    expect(within(picker).getByText('45 minutes')).toBeVisible();
    await userEvent.type(
      within(picker).getByRole('textbox', { name: 'Something else' }),
      'Takeout',
    );
    await userEvent.click(within(picker).getByRole('button', { name: 'Set' }));
    expect(await screen.findByRole('heading', { name: 'Takeout' })).toBeVisible();
    expect(server.writes).toEqual(['PUT 2026-12-15 {"title":"Takeout"}']);
  });

  it.each([
    { name: 'a dinner that is gone', sentence: 'That dinner is gone.' },
    {
      name: 'a cook who is not in the family',
      sentence: 'That cook is not someone in the family.',
    },
  ])('shows what the server said for $name, and keeps the picker open', async ({ sentence }) => {
    const { api } = planServer();
    renderModule(mealsModule, {
      at: '/meals',
      who: 'parent',
      api: { ...api, 'PUT /meals/plan/{date}': () => refuse(422, sentence) },
    });
    const picker = await chooseFajitas();
    expect(await within(picker).findByText(sentence)).toBeVisible();
    // The choice was not kept: the day behind still has no dinner.
    expect(screen.queryByRole('heading', { name: 'Chicken fajitas' })).toBeNull();
  });
});

describe('the list of our dinners in the picker', () => {
  it.each([
    {
      name: 'a list with dinners',
      recipes: undefined,
      shown: 'Chicken fajitas',
    },
    {
      name: 'an empty list',
      recipes: mealRecipeList({ recipes: [] }),
      shown: 'No dinners saved yet.',
    },
    {
      name: 'a list that failed',
      recipes: refuse(500, 'The recipes are down.'),
      shown: 'The recipes are down.',
    },
  ])('says it right for $name', async ({ recipes, shown }) => {
    const server = planServer(recipes ? { recipes } : {});
    renderModule(mealsModule, { at: '/meals', api: server.api, who: 'parent' });
    await pickFirstDay();
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Tuesday' });
    expect(await within(picker).findByText(shown, { exact: false })).toBeVisible();
    if (shown !== 'No dinners saved yet.') {
      expect(within(picker).queryByText('No dinners saved yet.')).toBeNull();
    }
  });
});

describe('pictures in the picker', () => {
  it.each([
    {
      name: 'a recipe with a picture shows it as sent',
      photoUrl: '/api/v1/meals/recipes/2/photo?size=card&v=3',
      hasImage: true,
    },
    { name: 'a recipe without one shows the drawn tile', photoUrl: undefined, hasImage: false },
  ])('$name', async ({ photoUrl, hasImage }) => {
    const server = planServer({
      recipes: mealRecipeList({
        recipes: [
          mealRecipeSummary({ id: 2, title: 'Chicken fajitas', ...(photoUrl && { photoUrl }) }),
        ],
      }),
    });
    renderModule(mealsModule, { at: '/meals', api: server.api, who: 'parent' });
    await pickFirstDay();
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Tuesday' });
    const name = await within(picker).findByText('Chicken fajitas');
    const row = name.closest('button');
    const image = row?.querySelector('img');
    if (hasImage) {
      expect(image).toHaveAttribute('src', photoUrl);
      // The name is beside the picture, so the picture says nothing of its own.
      expect(image).toHaveAttribute('alt', '');
    } else {
      expect(image).toBeNull();
    }
    // The row is still one button named for the dinner.
    expect(within(picker).getByRole('button', { name: /Chicken fajitas/ })).toBeVisible();
  });
});

describe('taking a day off the plan', () => {
  it.each([
    {
      name: 'a day with a recipe',
      change: 'Change',
      day: 'tonight',
      title: 'Pasta bake',
      date: TODAY,
    },
    {
      name: 'a day with only a title',
      change: 'Change',
      day: 'Wednesday',
      title: 'Leftovers',
      date: '2026-12-16',
    },
  ])('asks first, names the day, then clears $name', async ({ day, title, date }) => {
    const server = planServer();
    renderModule(mealsModule, { at: '/meals', api: server.api, who: 'parent' });
    const buttons = await screen.findAllByRole('button', { name: 'Change' });
    await userEvent.click(
      date === TODAY
        ? (buttons.at(0) ?? buttons[0] ?? document.body)
        : (buttons.at(1) ?? document.body),
    );
    const picker = await screen.findByRole('dialog', { name: `Pick a dinner for ${day}` });
    expect(within(picker).getByText(title, { selector: 'b' })).toBeVisible();
    await userEvent.click(within(picker).getByRole('button', { name: 'Take it off the plan' }));
    const ask = await screen.findByRole('dialog', {
      name: `Take ${day}'s dinner off the plan?`,
    });
    expect(server.writes).toEqual([]);
    await userEvent.click(within(ask).getByRole('button', { name: 'Keep it' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: /off the plan/ })).toBeNull();
    });
    expect(server.writes).toEqual([]);
    await userEvent.click(within(picker).getByRole('button', { name: 'Take it off the plan' }));
    await userEvent.click(
      within(await screen.findByRole('dialog', { name: /off the plan/ })).getByRole('button', {
        name: 'Take it off',
      }),
    );
    await waitFor(() => {
      expect(screen.queryByRole('heading', { name: title })).toBeNull();
    });
    expect(server.writes).toEqual([`DELETE ${date}`]);
  });
});
