import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { mealPlanDay, mealRecipe } from '@/test/wireFixtures';
import { mealsModule } from './module';

interface Put {
  date: string;
  servings: number;
}

/**
Opens today's dinner (cooked for 4 on the plan). The plan answers with whatever
`kept` holds, and the recipe with the servings asked for.
*/
async function openSheet({
  who = 'parent',
  answer,
}: {
  who?: 'parent' | 'kid' | 'wall';
  answer?: Stubs['PUT /meals/plan/{date}/servings'];
} = {}) {
  const kept = { servings: 4 };
  const sent: Put[] = [];
  renderModule(mealsModule, {
    at: '/meals',
    who,
    api: {
      'GET /meals/plan': (request) =>
        planStub({ 0: recipeDay({ title: 'Pasta bake', recipeId: 1, servings: kept.servings }) })(
          request,
        ),
      'GET /meals/recipes/{id}': ({ query }) =>
        mealRecipe({ servings: Number(query.get('servings') ?? kept.servings) }),
      'PUT /meals/plan/{date}/servings': (request) => {
        sent.push({ date: request.path['date'] ?? '', servings: request.body.servings });
        if (answer) return answer(request);
        kept.servings = request.body.servings;
        return mealPlanDay({
          date: request.path['date'] ?? '',
          title: 'Pasta bake',
          recipeId: 1,
          servings: kept.servings,
        });
      },
    },
  });
  await userEvent.click(await screen.findByRole('button', { name: 'Open Pasta bake' }));
  await screen.findByText('Serves 4');
  return { sent };
}

const save = () => screen.queryByRole('button', { name: 'Save for this dinner' });
const more = () => screen.getByRole('button', { name: 'More servings' });
const fewer = () => screen.getByRole('button', { name: 'Fewer servings' });

describe('keeping the servings for a dinner', () => {
  it.each([{ who: 'parent' as const }, { who: 'kid' as const }])(
    'for $who: the button is there only while the number differs from the day, and stepping sends nothing',
    async ({ who }) => {
      const { sent } = await openSheet({ who });
      expect(save()).toBeNull();
      await userEvent.click(more());
      expect(await screen.findByText('Serves 5')).toBeVisible();
      expect(save()).toBeVisible();
      await userEvent.click(fewer());
      expect(await screen.findByText('Serves 4')).toBeVisible();
      expect(save()).toBeNull();
      expect(sent).toEqual([]);
    },
  );

  it('sends the number for the sheet’s date, and the button goes once it is the day’s', async () => {
    const { sent } = await openSheet();
    await userEvent.click(more());
    await userEvent.click(more());
    await userEvent.click(await screen.findByRole('button', { name: 'Save for this dinner' }));
    await waitFor(() => {
      expect(sent.map((put) => put.servings)).toEqual([6]);
      expect(sent[0]?.date).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    });
    await waitFor(() => {
      expect(save()).toBeNull();
    });
    expect(screen.getByText('Serves 6')).toBeVisible();
  });

  it('asks a bare wall for a parent’s PIN when the server says it needs one', async () => {
    await openSheet({
      who: 'wall',
      answer: () => refuse(403, 'This needs a parent.', { type: 'parent_needed' }),
    });
    await userEvent.click(more());
    await userEvent.click(await screen.findByRole('button', { name: 'Save for this dinner' }));
    expect(await screen.findByRole('dialog', { name: "Parent's PIN" })).toBeVisible();
  });

  it('shows the server’s sentence in "Not changed" and keeps the number asked', async () => {
    await openSheet({ answer: () => refuse(422, 'Servings are one to 200.') });
    await userEvent.click(more());
    await userEvent.click(await screen.findByRole('button', { name: 'Save for this dinner' }));
    const dialog = await screen.findByRole('dialog', { name: 'Not changed' });
    expect(within(dialog).getByText('Servings are one to 200.')).toBeVisible();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Close' }));
    expect(screen.getByText('Serves 5')).toBeVisible();
    expect(save()).toBeVisible();
  });
});
