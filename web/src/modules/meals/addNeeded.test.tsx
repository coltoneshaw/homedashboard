import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { AddMealRecipeToList } from '@/lib/wire';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import {
  mealGroceryItem,
  mealIngredient,
  mealRecipe,
  mealUnparsedIngredient,
} from '@/test/wireFixtures';
import { mealsModule } from './module';

const recipe = mealRecipe({
  ingredients: [
    mealIngredient({ id: 1, name: 'penne', text: '2 cups penne', quantity: '2', unit: 'cups' }),
    mealUnparsedIngredient({ id: 2, name: '1 lb pizza dough', text: '1 lb pizza dough' }),
    mealUnparsedIngredient({ id: 3, name: 'salt', text: 'salt, to taste' }),
  ],
});

/**
Opens the sheet of today's dinner and then "Add what we need". Returns the bodies sent.
*/
async function openChoice(answer: Stubs['POST /meals/groceries/from-recipe'], servings?: number) {
  const sent: AddMealRecipeToList[] = [];
  const reads: number[] = [];
  renderModule(mealsModule, {
    at: '/meals',
    api: {
      'GET /meals/plan': planStub({
        0: recipeDay({ title: 'Pasta bake', recipeId: 1, ...(servings && { servings }) }),
      }),
      // The server scales when it is asked for servings, and gives the recipe as written when not.
      'GET /meals/recipes/{id}': ({ query }) => {
        reads.push(1);
        const asked = Number(query.get('servings') ?? 0);
        return asked === 0 || asked === recipe.baseServings
          ? recipe
          : mealRecipe({
              servings: asked,
              ingredients: [
                mealIngredient({
                  id: 1,
                  name: 'penne',
                  text: '2 cups penne',
                  quantity: '4',
                  unit: 'cups',
                }),
                ...recipe.ingredients.slice(1),
              ],
            });
      },
      ...(answer && {
        'POST /meals/groceries/from-recipe': (request) => {
          sent.push(request.body);
          return answer(request);
        },
      }),
    },
  });
  await userEvent.click(await screen.findByRole('button', { name: 'Open Pasta bake' }));
  await userEvent.click(await screen.findByRole('button', { name: 'Add what we need' }));
  const choice = await screen.findByRole('dialog', { name: 'Add what we need' });
  return { sent, choice, reads };
}

const added = () => ({
  items: [
    mealGroceryItem({ name: 'Penne', quantity: '4', unit: 'cups' }),
    mealGroceryItem({ id: 2, name: 'Pizza dough' }),
  ],
  unscaled: [],
});

describe('Add what we need', () => {
  it.each([
    { name: 'everything ticked', untick: [], ids: undefined },
    { name: 'some ticked', untick: ['salt, to taste'], ids: [1, 2] },
  ])('with $name sends the right ids and says what was added', async ({ untick, ids }) => {
    const { sent, choice } = await openChoice(added);
    for (const label of untick) {
      await userEvent.click(within(choice).getByRole('checkbox', { name: label }));
    }
    await userEvent.click(within(choice).getByRole('button', { name: 'Add to groceries' }));
    expect(await within(choice).findByText('On the list now')).toBeVisible();
    expect(within(choice).getByText('Pizza dough')).toBeVisible();
    // The amount is the list's, so a combined total shows.
    expect(within(choice).getByText('4 cups')).toBeVisible();
    expect(sent).toHaveLength(1);
    expect(sent[0]?.recipeId).toBe(1);
    expect(sent[0]?.ingredientIds).toEqual(ids);
    expect(sent[0]).not.toHaveProperty('servings');
  });

  it('holds the button when nothing is ticked', async () => {
    const { choice } = await openChoice(added);
    for (const name of ['2 cups penne', '1 lb pizza dough', 'salt, to taste']) {
      await userEvent.click(within(choice).getByRole('checkbox', { name }));
    }
    expect(within(choice).getByRole('button', { name: 'Add to groceries' })).toBeDisabled();
  });

  it.each([
    { status: 409, sentence: 'This recipe changed. Reload it and pick again.' },
    { status: 404, sentence: 'That recipe is not there any more.' },
    { status: 409, sentence: 'The grocery list is full.' },
  ])('shows the refusal "$sentence"', async ({ status, sentence }) => {
    const { choice } = await openChoice(() => refuse(status, sentence));
    await userEvent.click(within(choice).getByRole('button', { name: 'Add to groceries' }));
    expect(await within(choice).findByText(sentence)).toBeVisible();
    expect(within(choice).getByRole('button', { name: 'Add to groceries' })).toBeEnabled();
    expect(within(choice).queryByRole('button', { name: 'Reload' }) !== null).toBe(status === 409);
  });

  it('reads the recipe again and clears the ticks on Reload', async () => {
    const { choice, reads } = await openChoice(() =>
      refuse(409, 'This recipe changed. Reload it and pick again.'),
    );
    await userEvent.click(within(choice).getByRole('checkbox', { name: 'salt, to taste' }));
    await userEvent.click(within(choice).getByRole('button', { name: 'Add to groceries' }));
    const reload = await within(choice).findByRole('button', { name: 'Reload' });
    const before = reads.length;
    await userEvent.click(reload);
    await waitFor(() => {
      expect(reads.length).toBeGreaterThan(before);
    });
    expect(within(choice).queryByText('This recipe changed. Reload it and pick again.')).toBeNull();
    expect(within(choice).getByRole('checkbox', { name: 'salt, to taste' })).toBeChecked();
  });

  it('sends once when tapped twice', async () => {
    const { sent, choice } = await openChoice(async () => {
      await new Promise((resolve) => {
        setTimeout(resolve, 50);
      });
      return added();
    });
    await userEvent.dblClick(within(choice).getByRole('button', { name: 'Add to groceries' }));
    expect(await within(choice).findByText('On the list now')).toBeVisible();
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
  });

  it.each([
    { name: 'as written when the sheet is not scaled', servings: 4, cups: '2', note: false },
    { name: 'as written even when the sheet is scaled', servings: 8, cups: '2', note: true },
  ])('shows the amounts $name', async ({ servings, cups, note }) => {
    const { choice } = await openChoice(added, servings);
    expect(
      await within(choice).findByRole('checkbox', { name: `${cups} cups penne` }),
    ).toBeVisible();
    expect(within(choice).queryByText('Amounts for 4') !== null).toBe(note);
  });
});
