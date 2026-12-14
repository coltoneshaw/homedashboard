import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const yearWallRoutes: RouteObject[] = [
  {
    path: 'goals/year',
    lazy: async () => {
      const page = await import('./YearPage');
      return { Component: page.YearPage };
    },
  },
];

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const yearAdminRoutes: RouteObject[] = [
  {
    path: 'year',
    lazy: async () => {
      const page = await import('./YearAdminPage');
      return { Component: page.YearAdminPage };
    },
  },
];
