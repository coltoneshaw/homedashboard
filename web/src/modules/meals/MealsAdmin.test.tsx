import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderAdmin } from '@/test/renderModule';
import { refuse } from '@/test/renderUi';
import { mealRecipeList, mealRecipeSummary } from '@/test/wireFixtures';
import { mealsModule } from './module';

describe('MealsAdmin', () => {
  it.each([
    {
      name: 'a recipe with its time, servings and Mealie link',
      recipe: mealRecipeSummary({ editUrl: 'https://mealie.test/r/1' }),
      row: /Pasta bake.*45 minutes.*4/,
      link: true,
    },
    {
      name: 'a recipe without an edit address',
      recipe: mealRecipeSummary({ title: 'Tacos', prepMin: 90, cookMin: 0, servings: 6 }),
      row: /Tacos.*1 hour 30 minutes.*6/,
      link: false,
    },
  ])('lists $name', async ({ recipe, row, link }) => {
    renderAdmin(mealsModule, 'meals', {
      api: { 'GET /meals/recipes': () => mealRecipeList({ recipes: [recipe] }) },
    });
    expect(await screen.findByRole('row', { name: row })).toBeVisible();
    expect(screen.queryByRole('link', { name: 'Edit in Mealie' }) !== null).toBe(link);
    expect(screen.queryByRole('button', { name: 'Add a dinner' })).not.toBeInTheDocument();
  });

  it('says so when the dinners cannot be read', async () => {
    renderAdmin(mealsModule, 'meals', {
      api: { 'GET /meals/recipes': () => refuse(500, 'Mealie is not answering.') },
    });
    expect(await screen.findByText('Mealie is not answering.')).toBeVisible();
  });
});
