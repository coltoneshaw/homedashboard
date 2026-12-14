import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const mealsWallRoutes: RouteObject[] = [
  {
    path: 'meals',
    lazy: async () => {
      const page = await import('./MealsPage');
      return { Component: page.MealsPage };
    },
  },
  {
    path: 'meals/recipes/:recipeId',
    lazy: async () => {
      const page = await import('./RecipePage');
      return { Component: page.RecipePage };
    },
  },
];

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const mealsAdminRoutes: RouteObject[] = [
  {
    path: 'meals',
    lazy: async () => {
      const page = await import('./MealsAdminPage');
      return { Component: page.MealsAdminPage };
    },
  },
];
