import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { MealRecipe, SetMealRecipeOurs } from '@/lib/wire';
import { renderAdmin } from '@/test/renderModule';
import { refuse } from '@/test/renderUi';
import { mealRecipe, mealRecipeList, mealRecipeSummary, mealStockList } from '@/test/wireFixtures';
import { mealsModule } from './module';

const step = (id: number, text: string, daysBefore = 1) => ({ id, text, daysBefore });

function recipeWith(prep: MealRecipe['prep'], cook: number | 'anyone' = 1): MealRecipe {
  const { cookPersonId: _usual, ...rest } = mealRecipe({ id: 7, title: 'Pasta bake', prep });
  return cook === 'anyone' ? rest : { ...rest, cookPersonId: cook };
}

/**
Opens Admin, Meals and the editor for the one dinner. Returns the bodies sent.
*/
async function openEditor(
  recipe: MealRecipe,
  save: (body: SetMealRecipeOurs) => Response | MealRecipe | Promise<Response | MealRecipe> = () =>
    recipe,
) {
  const sent: SetMealRecipeOurs[] = [];
  renderAdmin(mealsModule, 'meals', {
    api: {
      'GET /meals/recipes': () =>
        mealRecipeList({ recipes: [mealRecipeSummary({ id: 7, title: 'Pasta bake' })] }),
      'GET /meals/stock': () => mealStockList([]),
      'GET /meals/recipes/{id}': () => recipe,
      'PUT /meals/recipes/{id}/ours': ({ body }) => {
        sent.push(body);
        return save(body);
      },
    },
  });
  await userEvent.click(await screen.findByRole('button', { name: 'Edit Pasta bake' }));
  const dialog = await screen.findByRole('dialog', { name: 'Edit Pasta bake' });
  await within(dialog).findByRole('button', { name: 'Add a step' });
  return { sent, dialog };
}

describe('the dinner editor', () => {
  it('opens with the cook and the steps the recipe has', async () => {
    const { dialog } = await openEditor(recipeWith([step(1, 'Thaw the chicken')]));
    expect(within(dialog).getByRole('textbox', { name: /Step 1/ })).toHaveValue('Thaw the chicken');
    expect(within(dialog).getByRole('combobox', { name: 'Cook' })).toHaveValue('1');
  });

  it('keeps the cook when only a step is edited', async () => {
    const { sent, dialog } = await openEditor(recipeWith([step(1, 'Thaw the chicken')], 1));
    const text = within(dialog).getByRole('textbox', { name: /Step 1/ });
    await userEvent.clear(text);
    await userEvent.type(text, 'Thaw the beef');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]).toEqual({
      cookPersonId: 1,
      prep: [{ text: 'Thaw the beef', daysBefore: 1 }],
    });
  });

  it('sends no cook for Anyone, and every step', async () => {
    const { sent, dialog } = await openEditor(
      recipeWith([step(1, 'Thaw the chicken'), step(2, 'Make the sauce', 0)], 'anyone'),
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]).toEqual({
      prep: [
        { text: 'Thaw the chicken', daysBefore: 1 },
        { text: 'Make the sauce', daysBefore: 0 },
      ],
    });
  });

  it('adds a step and removes a step', async () => {
    const { sent, dialog } = await openEditor(
      recipeWith([step(1, 'Thaw the chicken'), step(2, 'Make the sauce', 0)]),
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add a step' }));
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Step 3/ }), 'Set the table');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove step 1' }));
    expect(within(dialog).queryByRole('textbox', { name: /Step 3/ })).toBeNull();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.prep.map((each) => each.text)).toEqual(['Make the sauce', 'Set the table']);
    expect(sent[0]?.cookPersonId).toBe(1);
  });

  it('stops at ten steps', async () => {
    const ten = Array.from({ length: 10 }, (_unused, index) =>
      step(index + 1, `Step ${index + 1} text`),
    );
    const { dialog } = await openEditor(recipeWith(ten));
    expect(within(dialog).getByRole('button', { name: 'Add a step' })).toBeDisabled();
    expect(within(dialog).getByText('10 steps at most.')).toBeVisible();
  });

  it.each([
    { status: 404, sentence: 'That dinner is not there any more.' },
    { status: 422, sentence: 'A step needs words.' },
  ])('shows the refusal "$sentence"', async ({ status, sentence }) => {
    const { dialog } = await openEditor(recipeWith([step(1, 'Thaw the chicken')]), () =>
      refuse(status, sentence),
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText(sentence)).toBeVisible();
    expect(within(dialog).getByRole('button', { name: 'Save' })).toBeEnabled();
  });

  it('sends once when Save is tapped twice', async () => {
    const recipe = recipeWith([step(1, 'Thaw the chicken')]);
    const { sent, dialog } = await openEditor(recipe, async () => {
      await new Promise((resolve) => {
        setTimeout(resolve, 50);
      });
      return recipe;
    });
    await userEvent.dblClick(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Edit Pasta bake' })).toBeNull();
    });
    expect(sent).toHaveLength(1);
  });
});
