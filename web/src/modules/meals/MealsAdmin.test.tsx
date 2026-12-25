import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import userEvent from '@testing-library/user-event';
import { renderAdmin } from '@/test/renderModule';
import { refuse } from '@/test/renderUi';
import {
  mealRecipeList,
  mealRecipeSummary,
  mealStockItem,
  mealStockList,
} from '@/test/wireFixtures';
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
      api: {
        'GET /meals/recipes': () => mealRecipeList({ recipes: [recipe] }),
        'GET /meals/stock': () => mealStockList([]),
      },
    });
    expect(await screen.findByRole('row', { name: row })).toBeVisible();
    expect(screen.queryByRole('link', { name: 'Edit in Mealie' }) !== null).toBe(link);
    expect(screen.queryByRole('button', { name: 'Add a dinner' })).not.toBeInTheDocument();
  });

  it('says so when the dinners cannot be read', async () => {
    renderAdmin(mealsModule, 'meals', {
      api: {
        'GET /meals/recipes': () => refuse(500, 'Mealie is not answering.'),
        'GET /meals/stock': () => mealStockList([]),
      },
    });
    expect(await screen.findByText('Mealie is not answering.')).toBeVisible();
  });

  it.each([
    {
      name: 'what is in the house, with its place and count',
      stock: () => mealStockList([mealStockItem({ name: 'Lasagna', place: 'Freezer', count: 2 })]),
      expected: /Lasagna.*Freezer.*2/,
    },
    {
      name: 'a pantry item at one',
      stock: () => mealStockList([mealStockItem({ name: 'Rice', place: 'Pantry', count: 1 })]),
      expected: /Rice.*Pantry.*1/,
    },
  ])('lists $name', async ({ stock, expected }) => {
    renderAdmin(mealsModule, 'meals', {
      api: {
        'GET /meals/recipes': () => mealRecipeList({ recipes: [] }),
        'GET /meals/stock': stock,
      },
    });
    expect(await screen.findByRole('row', { name: expected })).toBeVisible();
  });

  it('says so when the house is empty', async () => {
    renderAdmin(mealsModule, 'meals', {
      api: {
        'GET /meals/recipes': () => mealRecipeList({ recipes: [] }),
        'GET /meals/stock': () => mealStockList([]),
      },
    });
    expect(await screen.findByText('Nothing in the house.')).toBeVisible();
  });

  it('says so when the house cannot be read', async () => {
    renderAdmin(mealsModule, 'meals', {
      api: {
        'GET /meals/recipes': () => mealRecipeList({ recipes: [] }),
        'GET /meals/stock': () => refuse(500, 'The house is not answering.'),
      },
    });
    expect(await screen.findByText('The house is not answering.')).toBeVisible();
  });

  it("shows the server's sentence when a count is refused", async () => {
    renderAdmin(mealsModule, 'meals', {
      api: {
        'GET /meals/recipes': () => mealRecipeList({ recipes: [] }),
        'GET /meals/stock': () => mealStockList([mealStockItem({ count: 999 })]),
        'PUT /meals/stock/{id}/count': () => refuse(409, 'There can be at most 999 of one thing.'),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'One more Lasagna' }));
    expect(await screen.findByText('There can be at most 999 of one thing.')).toBeVisible();
  });

  // What a finger presses is touch size: the counts and the Mealie link. (The pencil is a
  // soft IconButton, whose own `vars` drop the size: a task for the shared part.)
  it('draws what a finger presses at touch size', async () => {
    renderAdmin(mealsModule, 'meals', {
      api: {
        'GET /meals/recipes': () =>
          mealRecipeList({
            recipes: [mealRecipeSummary({ editUrl: 'https://mealie.test/r/1' })],
          }),
        'GET /meals/stock': () => mealStockList([mealStockItem()]),
      },
    });
    await screen.findByRole('button', { name: 'One less Lasagna' });
    const touch = '--ai-size: var(--wall-touch)';
    const styleOf = (name: string) =>
      screen.getByRole('button', { name }).getAttribute('style') ?? '';
    await screen.findByRole('button', { name: 'Edit Pasta bake' });
    expect(styleOf('One less Lasagna')).toContain(touch);
    expect(styleOf('One more Lasagna')).toContain(touch);
    expect(screen.getByRole('link', { name: 'Edit in Mealie' })).toHaveClass(/hit/);
  });
});
