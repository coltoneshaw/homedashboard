import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const rewardsWallRoutes: RouteObject[] = [
  {
    path: 'chores',
    lazy: async () => {
      const page = await import('./ChoresPage');
      return { Component: page.ChoresPage };
    },
  },
];

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const rewardsAdminRoutes: RouteObject[] = [
  {
    path: 'rewards',
    lazy: async () => {
      const page = await import('./RewardsAdminPage');
      return { Component: page.RewardsAdminPage };
    },
  },
];
