import type { RouteObject } from 'react-router';

/**
This feature's pages inside the wall. The export name is fixed: the router imports it.
*/
export const notConnectedWallRoutes: RouteObject[] = [
  {
    path: 'house',
    lazy: async () => {
      const page = await import('./HousePage');
      return { Component: page.HousePage };
    },
  },
  {
    path: 'movies',
    lazy: async () => {
      const page = await import('./MoviesPage');
      return { Component: page.MoviesPage };
    },
  },
  {
    path: 'money',
    lazy: async () => {
      const page = await import('./MoneyPage');
      return { Component: page.MoneyPage };
    },
  },
];

/**
This feature's pages under /admin. The export name is fixed: the router imports it.
*/
export const integrationsAdminRoutes: RouteObject[] = [
  {
    path: 'integrations',
    lazy: async () => {
      const page = await import('./IntegrationsAdminPage');
      return { Component: page.IntegrationsAdminPage };
    },
  },
];
