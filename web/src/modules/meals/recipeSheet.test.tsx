import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { freeDay, planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { mealIngredient, mealRecipe, mealStep, mealUnparsedIngredient } from '@/test/wireFixtures';
import { mealsModule } from './module';
import { ingredientRow } from './ingredientWords';

const recipe = mealRecipe({
  servings: 4,
  editUrl: 'http://mealie.test/g/home/r/pasta-bake',
  photoUrl: '/api/v1/meals/recipes/1/photo?size=card&v=1',
  photoFullUrl: '/api/v1/meals/recipes/1/photo?size=full&v=1',
  ingredients: [
    mealIngredient({ id: 1, name: 'penne', text: '2 cups penne', quantity: '2', unit: 'cups' }),
    mealUnparsedIngredient({
      id: 2,
      name: '1 lb pizza dough',
      text: '1 lb pizza dough',
    }),
    mealUnparsedIngredient({ id: 3, name: 'salt', text: 'salt, to taste' }),
  ],
  steps: [
    mealStep({ id: 1, text: 'Boil the pasta.', uses: [1] }),
    mealStep({ id: 2, text: 'Bake it.', uses: [] }),
  ],
});

function open(api: Stubs, who: 'parent' | 'kid' = 'parent') {
  renderModule(mealsModule, { at: '/meals', api, who });
}

const withPlan = (days: Parameters<typeof planStub>[0]) => ({
  'GET /meals/plan': planStub(days),
});

describe('the dinner sheet', () => {
  it('shows the recipe: amounts, the line as written, steps naming what they use, the edit link and the big picture', async () => {
    open({
      ...withPlan({ 0: recipeDay({ title: 'Pasta bake', recipeId: 1 }) }),
      'GET /meals/recipes/{id}': () => recipe,
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Open Pasta bake' }));
    const sheet = await screen.findByRole('dialog');
    // Scaled amount and name; the unscaled line is not drawn beside it.
    expect(await within(sheet).findByText('penne')).toBeVisible();
    expect(within(sheet).getByText('cups')).toBeVisible();
    expect(within(sheet).queryByText('2 cups penne')).toBeNull();
    expect(within(sheet).getByText('1 lb pizza dough')).toBeVisible();
    expect(within(sheet).getAllByText('1 lb pizza dough')).toHaveLength(1);
    expect(within(sheet).getByText('Uses penne')).toBeVisible();
    expect(within(sheet).getByRole('link', { name: 'Edit in Mealie' })).toHaveAttribute(
      'href',
      'http://mealie.test/g/home/r/pasta-bake',
    );
    expect(within(sheet).getByRole('img', { name: 'Pasta bake' })).toHaveAttribute(
      'src',
      '/api/v1/meals/recipes/1/photo?size=full&v=1',
    );
  });

  it('asks for other servings and reads the recipe again', async () => {
    const asked: (string | null)[] = [];
    open({
      ...withPlan({ 0: recipeDay({ title: 'Pasta bake', recipeId: 1, servings: 4 }) }),
      'GET /meals/recipes/{id}': ({ query }) => {
        asked.push(query.get('servings'));
        return recipe;
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Open Pasta bake' }));
    const sheet = await screen.findByRole('dialog');
    await userEvent.click(await within(sheet).findByRole('button', { name: 'More servings' }));
    await within(sheet).findByText('penne');
    expect(asked).toEqual(['4', '5']);
  });

  it.each([
    {
      name: 'a recipe that will not load says so',
      api: { 'GET /meals/recipes/{id}': () => refuse(500, 'Down.') },
      words: 'Could not load the recipe',
    },
    {
      name: 'a recipe with nothing in it says so',
      api: { 'GET /meals/recipes/{id}': () => mealRecipe({ ingredients: [], steps: [] }) },
      words: 'Nothing needed',
    },
  ])('$name', async ({ api, words }) => {
    open({ ...withPlan({ 0: recipeDay({ title: 'Pasta bake', recipeId: 1 }) }), ...api });
    await userEvent.click(await screen.findByRole('button', { name: 'Open Pasta bake' }));
    const sheet = await screen.findByRole('dialog');
    const found = await within(sheet).findAllByText(words);
    expect(found.length).toBeGreaterThan(0);
  });

  it('gives no edit link to a reader the server sent none', async () => {
    open(
      {
        ...withPlan({ 0: recipeDay({ title: 'Pasta bake', recipeId: 1 }) }),
        'GET /meals/recipes/{id}': () => {
          const { editUrl: _editUrl, ...rest } = recipe;
          return rest;
        },
      },
      'kid',
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Open Pasta bake' }));
    const sheet = await screen.findByRole('dialog');
    await within(sheet).findByText('penne');
    expect(within(sheet).queryByRole('link', { name: 'Edit in Mealie' })).toBeNull();
  });

  it('a day with only a name reads no recipe', async () => {
    let asked = 0;
    open({
      ...withPlan({ 0: freeDay('Leftovers') }),
      'GET /meals/recipes/{id}': () => {
        asked += 1;
        return recipe;
      },
    });
    await screen.findByText('Leftovers');
    expect(asked).toBe(0);
  });
});

describe('the dinner photo', () => {
  it.each([
    { name: 'a day with a photo', photoUrl: '/api/v1/meals/recipes/1/photo?size=card&v=1' },
    { name: 'a day without one', photoUrl: undefined },
  ])('$name: the card shows it, or the drawn tile', async ({ photoUrl }) => {
    open(withPlan({ 0: recipeDay({ title: 'Pasta bake', ...(photoUrl && { photoUrl }) }) }));
    await screen.findByRole('heading', { name: 'Pasta bake' });
    const picture = screen.getAllByRole('img', { name: /Pasta bake/ })[0];
    if (photoUrl) expect(picture).toHaveAttribute('src', photoUrl);
    else expect(picture).toHaveAccessibleName('Pasta bake, no picture yet');
  });

  it('falls back to the drawn tile when the picture will not load', async () => {
    open(withPlan({ 0: recipeDay({ title: 'Pasta bake', photoUrl: '/gone.webp' }) }));
    await screen.findByRole('heading', { name: 'Pasta bake' });
    const [picture] = screen.getAllByRole('img', { name: 'Pasta bake' });
    if (!picture) throw new Error('no picture');
    picture.dispatchEvent(new Event('error'));
    expect(
      await screen.findAllByRole('img', { name: 'Pasta bake, no picture yet' }),
    ).not.toHaveLength(0);
  });
});

describe('an ingredient row', () => {
  it.each([
    {
      name: 'a parsed one is the scaled amount and the name',
      item: mealIngredient({ name: 'penne', text: '2 cups penne', quantity: '3', unit: 'cups' }),
      row: { lead: 'penne', quantity: '3', unit: 'cups' },
    },
    {
      name: 'an unparsed line whose name is the same line shows it once',
      item: mealUnparsedIngredient({
        name: '1 lb pizza dough',
        text: '1 lb pizza dough',
      }),
      row: { lead: '1 lb pizza dough' },
    },
    {
      name: 'a name that differs only in case is not shown twice',
      item: mealUnparsedIngredient({ name: 'Salt', text: 'salt' }),
      row: { lead: 'salt' },
    },
    {
      name: 'a long line has an empty name and shows the line',
      item: mealUnparsedIngredient({ name: '', text: 'a very long line' }),
      row: { lead: 'a very long line' },
    },
    {
      name: 'a name that says something else follows the line, with the note',
      item: mealUnparsedIngredient({
        name: 'salt',
        text: 'salt, to taste',

        note: 'fine',
      }),
      row: { lead: 'salt, to taste', detail: 'salt, fine' },
    },
  ])('$name', ({ item, row }) => {
    expect(ingredientRow(item)).toMatchObject({ id: String(item.id), ...row });
    if (!('quantity' in row)) expect(ingredientRow(item)).not.toHaveProperty('quantity');
    if (!('detail' in row)) expect(ingredientRow(item)).not.toHaveProperty('detail');
  });
});
