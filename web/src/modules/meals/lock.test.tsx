import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderAdmin } from '@/test/renderModule';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import {
  mealGroceryItem,
  mealGroceryList,
  mealPlanPrep,
  mealRecipe,
  mealRecipeList,
  mealRecipeSummary,
  mealStockList,
  session,
  todoResult,
  todo,
} from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { mealsModule } from './module';

// The default clock is Monday, December 14, 2026.
function dayFor(prep: ReturnType<typeof mealPlanPrep>, cook: 'nobody' | { cookPersonId?: number }) {
  const day = recipeDay({ title: 'Crock pot pulled pork', recipeId: 2, prep: [prep] });
  if (cook === 'nobody') {
    const { cookPersonId: _gone, ...rest } = day;
    return rest;
  }
  return { ...day, ...cook };
}

function server(
  prep: ReturnType<typeof mealPlanPrep>,
  cook: 'nobody' | { cookPersonId?: number } = {},
  dayOffset: 0 | 1 = 1,
) {
  const sent: string[] = [];
  const api: Stubs = {
    'GET /meals/plan': planStub({
      [dayOffset]: dayFor(prep, cook),
    }),
    'GET /meals/recipes/{id}': () => mealRecipe(),
    'PUT /todos/{source}/{id}/done': ({ path }) => {
      sent.push(`PUT ${path['id'] ?? ''}`);
      return todoResult({ todo: todo({ source: 'mealPrep', id: path['id'] ?? '' }) });
    },
    'DELETE /todos/{source}/{id}/done': ({ path }) => {
      sent.push(`DELETE ${path['id'] ?? ''}`);
      return todoResult({ todo: todo({ source: 'mealPrep', id: path['id'] ?? '' }) });
    },
  };
  return { sent, api };
}

const step = (canTick: boolean) => mealPlanPrep({ id: 7, text: 'Start', canTick });

const tonightHost = defineModule({
  id: 'tonighthost',
  name: 'Host',
  routes: [
    {
      path: '/tonight',
      Component: () => (
        <BoardPage
          board="host"
          title="Host"
          defaults={[{ id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' }]}
        />
      ),
    },
  ],
});

const ticked = (canUntick: boolean) =>
  mealPlanPrep({ id: 7, text: 'Start', canUntick, doneAt: '2026-12-14T15:00:00Z' });

describe('a get-ahead step this reader may not tick', () => {
  it('is words on the week card, with nothing to tap, and the one they may tick is a checkbox', async () => {
    const locked = server(step(false));
    renderModule(mealsModule, { at: '/meals', api: locked.api, who: 'kid' });
    expect(await screen.findByText('Start')).toBeVisible();
    expect(screen.queryByRole('checkbox', { name: 'Start' })).toBeNull();
    expect(screen.getByRole('img', { name: 'Locked' })).toBeVisible();
    await userEvent.click(screen.getByText('Start'));
    expect(locked.sent).toEqual([]);
  });

  it('is a pill with no tap on the dinner sheet', async () => {
    const locked = server(step(false));
    renderModule(mealsModule, { at: '/meals', api: locked.api, who: 'kid' });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Open Crock pot pulled pork' }),
    );
    const sheet = await screen.findByRole('dialog');
    expect(await within(sheet).findByText('Start')).toBeVisible();
    expect(within(sheet).queryByRole('checkbox', { name: /Start/ })).toBeNull();
    expect(within(sheet).getByRole('img', { name: 'Locked' })).toBeVisible();
    expect(locked.sent).toEqual([]);
  });

  it('a ticked step the reader may take back is pressable, and a refused untick (a race) shows the sentence and stays ticked', async () => {
    const done = server(ticked(true));
    renderModule(mealsModule, {
      at: '/meals',
      who: 'kid',
      api: {
        ...done.api,
        'DELETE /todos/{source}/{id}/done': () =>
          refuse(403, 'Only who ticked it can take that back.'),
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Start' }));
    const dialog = await screen.findByRole('dialog', { name: 'Not changed' });
    expect(within(dialog).getByText('Only who ticked it can take that back.')).toBeVisible();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Close' }));
    expect(screen.getByRole('checkbox', { name: 'Start' })).toBeChecked();
  });

  it.each([
    { name: 'canTick true', canTick: true },
    { name: 'canTick false', canTick: false },
  ])(
    'a ticked step with canUntick false and $name is done and locked, on the week card and the sheet, and nothing is sent',
    async ({ canTick }) => {
      const done = server(
        mealPlanPrep({
          id: 7,
          text: 'Start',
          canTick,
          canUntick: false,
          doneAt: '2026-12-14T15:00:00Z',
        }),
      );
      renderModule(mealsModule, { at: '/meals', api: done.api, who: 'kid' });
      expect(await screen.findByText('Start')).toBeVisible();
      expect(screen.queryByRole('checkbox', { name: 'Start' })).toBeNull();
      expect(screen.getByRole('img', { name: 'Done' })).toBeVisible();
      expect(screen.getByRole('img', { name: 'Locked' })).toBeVisible();
      // Done is said the same way on the card and in the pill: the words are struck.
      expect(screen.getByText('Start').className).toContain('done');
      await userEvent.click(screen.getByText('Start'));
      await userEvent.click(screen.getByRole('button', { name: 'Open Crock pot pulled pork' }));
      const sheet = await screen.findByRole('dialog');
      expect(within(sheet).queryByRole('checkbox', { name: /Start/ })).toBeNull();
      expect(within(sheet).getByRole('img', { name: 'Done' })).toBeVisible();
      expect(within(sheet).getByRole('img', { name: 'Locked' })).toBeVisible();
      expect(within(sheet).getByText('Start').className).toContain('struck');
      await userEvent.click(within(sheet).getByText('Start'));
      expect(done.sent).toEqual([]);
    },
  );

  it('can be ticked when the server says it may', async () => {
    const open = server(step(true));
    renderModule(mealsModule, { at: '/meals', api: open.api, who: 'kid' });
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Start' }));
    await waitFor(() => {
      expect(open.sent).toEqual(['PUT 7']);
    });
  });

  it("a bare wall asks who it is, sends the tick for the one picked, and a locked screen then asks for a parent's PIN", async () => {
    const open = server(step(true));
    const sent: string[] = [];
    const face = { in: false };
    const asFi = session({ isLocked: true, kind: 'pin', personId: 3, role: 'kid' });
    renderModule(mealsModule, {
      at: '/meals',
      who: 'wall',
      api: {
        ...open.api,
        'GET /session': () => (face.in ? asFi : session({ isLocked: true })),
        'POST /session/face': () => {
          face.in = true;
          return asFi;
        },
        'PUT /todos/{source}/{id}/done': ({ path }) => {
          sent.push(`PUT ${path['id'] ?? ''}`);
          return refuse(423, "This screen is locked. It needs a parent's PIN.");
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Start' }));
    const who = await screen.findByRole('dialog', { name: 'Who is it?' });
    expect(sent).toEqual([]);
    await userEvent.click(within(who).getByRole('button', { name: /Fi/ }));
    expect(await screen.findByRole('dialog', { name: /parent's PIN/i })).toBeVisible();
    expect(sent).toEqual(['PUT 7']);
  });

  it('is words on the Tonight tile too, and a click sends nothing', async () => {
    const locked = server(step(false), {}, 0);
    renderModule(tonightHost, { at: '/tonight', beside: [mealsModule], api: locked.api });
    expect(await screen.findByText('Start')).toBeVisible();
    expect(screen.queryByRole('checkbox', { name: 'Start' })).toBeNull();
    expect(screen.getByRole('img', { name: 'Locked' })).toBeVisible();
    await userEvent.click(screen.getByText('Start'));
    expect(locked.sent).toEqual([]);
  });
});

describe('a cook, or a person on the list, who is not in the family', () => {
  it.each([
    { name: 'no cook', cook: 'nobody' as const },
    { name: 'a cook who is gone', cook: { cookPersonId: 999 } },
  ])('draws the dinner with $name and no face', async ({ cook }) => {
    const { api } = server(step(true), cook);
    renderModule(mealsModule, { at: '/meals', api });
    expect(await screen.findByRole('heading', { name: 'Crock pot pulled pork' })).toBeVisible();
    expect(screen.queryByText(/cooks/)).toBeNull();
    expect(screen.queryByText(/undefined/)).toBeNull();
  });

  it.each([
    { name: 'no one added or ticked it', item: mealGroceryItem({ name: 'Milk' }) },
    {
      name: 'a person who is gone did',
      item: mealGroceryItem({ name: 'Milk', addedBy: 999, tickedBy: 998, isGot: true }),
    },
  ])('lists a grocery item when $name', async ({ item }) => {
    const { api } = server(step(true));
    renderModule(mealsModule, {
      at: '/meals',
      api: { ...api, 'GET /meals/groceries': () => mealGroceryList([item]) },
    });
    expect(await screen.findByRole('checkbox', { name: /Milk/ })).toBeVisible();
    expect(screen.queryByText(/undefined/)).toBeNull();
    expect(screen.queryByText(/998|999/)).toBeNull();
  });
});

describe('Admin, Meals: the get-ahead count', () => {
  it.each([
    { count: 0, words: 'None' },
    { count: 1, words: '1 step' },
    { count: 2, words: '2 steps' },
  ])('says "$words" for $count', async ({ count, words }) => {
    renderAdmin(mealsModule, 'meals', {
      api: {
        'GET /meals/recipes': () =>
          mealRecipeList({
            recipes: [mealRecipeSummary({ id: 7, title: 'Pasta bake', prepCount: count })],
          }),
        'GET /meals/stock': () => mealStockList([]),
      },
    });
    expect(await screen.findByText(words)).toBeVisible();
  });
});
